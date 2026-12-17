// Mitsabo PC : kit de maintenance Windows portable (clé USB) avec agent IA.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/agent"
	"github.com/Andoromain/mitsabo-pc/internal/config"
	c "github.com/Andoromain/mitsabo-pc/internal/console"
	"github.com/Andoromain/mitsabo-pc/internal/report"
	"github.com/Andoromain/mitsabo-pc/internal/session"
	"github.com/Andoromain/mitsabo-pc/internal/tools"
	"github.com/Andoromain/mitsabo-pc/internal/winmcp"
)

// version est remplacée à la compilation par le workflow de release (-X main.version=…).
var version = "0.1.0"

var (
	baseDir string
	cfg     *config.Config
	dryRun  bool
)

func main() {
	c.Setup()
	flag.BoolVar(&dryRun, "dry-run", false, "mode simulation : aucune action n'est exécutée")
	flag.Usage = func() {
		fmt.Println(`Mitsabo PC ` + version + `
Usage :
  mitsabo              menu interactif
  mitsabo diag         diagnostic rapide + rapport, sans IA
  mitsabo agent        agent IA directement
  mitsabo setkey       enregistrer la clé API (chiffrée)
  mitsabo tools        lister les outils
  mitsabo run OUTIL [clé=valeur…]
                       lancer un outil (JSON sur la sortie ; confirmation pour une action)
Options :
  -dry-run              simulation : les actions ne sont pas exécutées`)
	}
	flag.Parse()

	baseDir = exeDir()
	var err error
	cfg, err = config.Load(baseDir)
	if err != nil {
		fmt.Println(c.Red + "config.json illisible : " + err.Error() + c.Reset)
	}
	dryRun = dryRun || cfg.DryRun

	if runtime.GOOS != "windows" {
		fmt.Println(c.Yellow + "Attention : Mitsabo PC est conçu pour Windows 10/11." + c.Reset)
	}

	switch flag.Arg(0) {
	case "version", "--version", "-v":
		fmt.Println("Mitsabo PC " + version)
		return
	case "diag":
		quickDiag()
		return
	case "agent":
		runAgent()
		return
	case "setkey":
		setKey()
		return
	case "tools":
		listTools()
		return
	case "run":
		os.Exit(runOne(flag.Args()[1:]))
	}
	menu()
}

func exeDir() string {
	if d := os.Getenv("MITSABO_HOME"); d != "" {
		return d
	}
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return filepath.Dir(p)
}

func banner() {
	host, _ := os.Hostname()
	fmt.Printf("\n%s%s Mitsabo PC %s %s— %s%s", c.Bold, c.Cyan, version, c.Reset, host, c.Reset)
	if dryRun {
		fmt.Print(c.Yellow + "  [SIMULATION]" + c.Reset)
	}
	fmt.Println()
}

func menu() {
	for {
		banner()
		fmt.Println(`  1. Diagnostic rapide (sans IA) + rapport
  2. Agent IA : décrire le problème
  3. Lancer un outil manuellement
  4. Historique de ce PC
  5. Ouvrir le dossier des rapports
  6. Configurer la clé API
  7. Mode simulation : ` + onOff(dryRun) + `
  8. Installer des logiciels (Chrome, Firefox, Opera, Teams, Citrix…)
  0. Quitter`)
		switch c.ReadLine("\nChoix : ") {
		case "1":
			quickDiag()
		case "2":
			runAgent()
		case "3":
			manualTools()
		case "4":
			host, _ := os.Hostname()
			fmt.Println("\n" + report.HistoryText(baseDir, host))
		case "5":
			host, _ := os.Hostname()
			dir := report.MachineDir(baseDir, host)
			_ = os.MkdirAll(dir, 0o755)
			openPath(dir)
		case "6":
			setKey()
		case "7":
			dryRun = !dryRun
		case "8":
			installApps()
		case "0", "q", "quit":
			return
		}
	}
}

func onOff(b bool) string {
	if b {
		return c.Yellow + "ACTIVÉ" + c.Reset
	}
	return "désactivé"
}

// interruptible renvoie un contexte annulé par Ctrl+C (le programme continue).
func interruptible() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt)
}

// ---------------------------------------------------------------- diagnostic

func newSession() *session.Session {
	s := session.New(baseDir, dryRun)
	s.OnInfo = consoleUI{}.Info
	return s
}

func quickDiag() {
	s := newSession()
	defer s.Close()
	ctx, cancel := interruptible()
	defer cancel()
	fmt.Println("\n" + c.Bold + "Diagnostic rapide" + c.Reset + c.Dim + "  (Ctrl+C pour interrompre)" + c.Reset)
	for i, name := range tools.DiagnosticSet {
		if ctx.Err() != nil {
			fmt.Println(c.Yellow + "Interrompu." + c.Reset)
			break
		}
		t, _ := tools.Get(name)
		fmt.Printf("  [%2d/%d] %-32s", i+1, len(tools.DiagnosticSet), t.Label)
		call := s.Exec(ctx, name, nil, nil)
		printStatus(call)
	}
	alerts, _ := report.Analyze(s.Latest)
	printAlerts(alerts)
	saveAndOffer(s, "Diagnostic rapide")
}

func printStatus(call session.Call) {
	switch call.Status {
	case "ok":
		fmt.Printf("%s✓%s %s%.1fs%s\n", c.Green, c.Reset, c.Dim, call.Duration, c.Reset)
	case "refusé", "simulé":
		fmt.Printf("%s%s%s\n", c.Yellow, call.Status, c.Reset)
	default:
		msg := call.Error
		if msg == "" {
			var m map[string]any
			if json.Unmarshal([]byte(call.Output), &m) == nil {
				if e, ok := m["error"].(string); ok {
					msg = e
				}
			}
		}
		fmt.Printf("%s✗ %s%s\n", c.Red, truncate(msg, 90), c.Reset)
	}
}

func printAlerts(alerts []report.Alert) {
	fmt.Println("\n" + c.Bold + "Constats" + c.Reset)
	if len(alerts) == 0 {
		fmt.Println(c.Green + "  Aucun problème détecté par les règles automatiques." + c.Reset)
		return
	}
	for _, a := range alerts {
		col := c.Blue
		switch a.Level {
		case report.Crit:
			col = c.Red
		case report.Warn:
			col = c.Yellow
		}
		fmt.Printf("  %s● %-9s%s %s : %s\n", col, a.Level, c.Reset, a.Area, a.Text)
		if a.Advice != "" {
			fmt.Printf("    %s→ %s%s\n", c.Dim, a.Advice, c.Reset)
		}
	}
}

func saveAndOffer(s *session.Session, mode string) {
	p, err := report.Save(s, mode)
	if err != nil {
		fmt.Println(c.Red + "Rapport non enregistré : " + err.Error() + c.Reset)
		return
	}
	fmt.Println("\nRapport : " + p)
	if c.YesNo("Ouvrir le rapport ?") {
		openPath(p)
	}
}

func openPath(p string) {
	if runtime.GOOS == "windows" {
		_ = exec.Command("explorer.exe", p).Start()
	}
}

// ---------------------------------------------------------------- agent

type consoleUI struct{}

func (consoleUI) Assistant(text string) {
	fmt.Printf("\n%sAgent%s\n%s\n", c.Bold+c.Cyan, c.Reset, strings.TrimSpace(text))
}

func (consoleUI) ToolStart(t *tools.Tool, in map[string]any) {
	if t.Kind == tools.Read {
		fmt.Printf("  %s→ %s%s ", c.Dim, t.Label, c.Reset)
	}
}

func (consoleUI) ToolEnd(call session.Call) {
	if call.Kind == "action" {
		fmt.Print("  ")
		printStatus(call)
		return
	}
	printStatus(call)
}

func (consoleUI) Confirm(t *tools.Tool, in map[string]any) bool {
	fmt.Printf("\n%s┌─ ACTION : %s%s\n", c.Yellow+c.Bold, t.Label, c.Reset)
	keys := make([]string, 0, len(in))
	for k := range in {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s│%s  %s = %v\n", c.Yellow, c.Reset, k, in[k])
	}
	if dryRun {
		fmt.Printf("%s│%s  (simulation : rien ne sera exécuté)\n", c.Yellow, c.Reset)
	}
	ok := c.YesNo(c.Yellow + "└─" + c.Reset + " Exécuter")
	if ok && t.Timeout >= 10*time.Minute {
		fmt.Println(c.Dim + "  Opération longue, patiente… (Ctrl+C pour annuler)" + c.Reset)
	}
	return ok
}

func (consoleUI) Info(msg string) {
	fmt.Println("  " + c.Dim + msg + c.Reset)
}

func apiKey() (string, error) {
	if k := os.Getenv("ANTHROPIC_API_KEY"); k != "" {
		return k, nil
	}
	if !cfg.HasKey() {
		fmt.Println(c.Yellow + "Aucune clé API enregistrée." + c.Reset)
		if !c.YesNo("La configurer maintenant ?") {
			return "", errors.New("clé API absente")
		}
		setKey()
		if !cfg.HasKey() {
			return "", errors.New("clé API absente")
		}
	}
	for i := 0; i < 3; i++ {
		k, err := cfg.Key(c.ReadPassword("Mot de passe de la clé API : "))
		if err == nil {
			return k, nil
		}
		fmt.Println(c.Red + err.Error() + c.Reset)
	}
	return "", errors.New("trop d'essais")
}

func runAgent() {
	key, err := apiKey()
	if err != nil {
		fmt.Println(c.Red + err.Error() + c.Reset)
		fmt.Println("Sans IA, utilise le diagnostic rapide (menu 1).")
		return
	}
	s := newSession()
	defer s.Close()
	skills := agent.LoadSkills(filepath.Join(baseDir, "skills"))
	client := &agent.Client{APIKey: key, Model: cfg.Model, MaxTokens: cfg.MaxTokens}
	wctx, wcancel := interruptible()
	wm := winmcp.Attach(wctx, s, baseDir, version, cfg.WindowsMCP, consoleUI{}.Info)
	wcancel()
	defer wm.Detach(s)
	a := agent.New(client, s, skills, consoleUI{}, func() string { return report.HistoryText(baseDir, s.Machine) })

	fmt.Printf("\n%sAgent Mitsabo PC%s — modèle %s, %d skills chargés%s\n", c.Bold+c.Cyan, c.Reset, cfg.Model, len(skills), simTag())
	fmt.Println(c.Dim + "Décris le problème. Commandes : /rapport  /quitter  /aide   (Ctrl+C interrompt une étape)" + c.Reset)
	for {
		text := c.ReadLine("\n" + c.Bold + "Toi > " + c.Reset)
		switch strings.ToLower(text) {
		case "":
			continue
		case "/aide", "/help":
			fmt.Println("  /rapport   synthèse IA + rapport HTML\n  /quitter   terminer (propose le rapport)\n  /cout      tokens consommés")
			continue
		case "/cout":
			fmt.Printf("  Entrée %d · sortie %d · lus depuis le cache %d tokens\n", a.Usage.In, a.Usage.Out, a.Usage.CacheRead)
			continue
		case "/rapport":
			finishAgent(a, s)
			return
		case "/quitter", "/quit", "/q", "exit":
			if len(s.Calls) > 0 && c.YesNo("Générer le rapport avant de quitter ?") {
				finishAgent(a, s)
			}
			return
		}
		ctx, cancel := interruptible()
		err := a.Send(ctx, text)
		cancel()
		if err != nil {
			if errors.Is(err, context.Canceled) {
				fmt.Println(c.Yellow + "Interrompu." + c.Reset)
			} else {
				fmt.Println(c.Red + err.Error() + c.Reset)
			}
		}
	}
}

func simTag() string {
	if dryRun {
		return c.Yellow + " [SIMULATION]" + c.Reset
	}
	return ""
}

func finishAgent(a *agent.Agent, s *session.Session) {
	fmt.Println(c.Dim + "Rédaction de la synthèse…" + c.Reset)
	ctx, cancel := interruptible()
	sum, err := a.Summarize(ctx)
	cancel()
	if err != nil {
		fmt.Println(c.Red + "Synthèse impossible : " + err.Error() + c.Reset)
	}
	s.Summary = sum
	if sum != "" {
		fmt.Println("\n" + sum)
	}
	saveAndOffer(s, "Intervention avec agent IA")
}

// ---------------------------------------------------------------- manuel

func manualTools() {
	s := newSession()
	defer s.Close()
	all := tools.All()
	for {
		fmt.Println("\n" + c.Bold + "Outils" + c.Reset)
		for i, t := range all {
			kind := c.Green + "lecture" + c.Reset
			if t.Kind == tools.Action {
				kind = c.Yellow + "action " + c.Reset
			}
			fmt.Printf("  %2d. [%s] %s\n", i+1, kind, t.Label)
		}
		fmt.Println("   0. Retour (propose le rapport)")
		ch := c.ReadLine("\nOutil : ")
		n, err := strconv.Atoi(ch)
		if err != nil || n < 0 || n > len(all) {
			continue
		}
		if n == 0 {
			if len(s.Calls) > 0 && c.YesNo("Générer le rapport ?") {
				saveAndOffer(s, "Intervention manuelle")
			}
			return
		}
		t := all[n-1]
		in := askParams(t)
		ctx, cancel := interruptible()
		fmt.Printf("  %s… ", t.Label)
		call := s.Exec(ctx, t.Name, in, consoleUI{}.Confirm)
		cancel()
		printStatus(call)
		if call.Status == "ok" || call.Status == "erreur" {
			fmt.Println(pretty(call.Output))
		}
	}
}

func askParams(t *tools.Tool) map[string]any {
	in := map[string]any{}
	props, _ := t.Schema["properties"].(map[string]any)
	req := map[string]bool{}
	if r, ok := t.Schema["required"].([]string); ok {
		for _, k := range r {
			req[k] = true
		}
	}
	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p, _ := props[k].(map[string]any)
		typ, _ := p["type"].(string)
		desc, _ := p["description"].(string)
		hint := desc
		if typ == "array" {
			if items, ok := p["items"].(map[string]any); ok {
				if e, ok := items["enum"].([]string); ok {
					hint = "séparés par des virgules : " + strings.Join(e, ", ")
				}
			}
		}
		opt := ""
		if !req[k] {
			opt = ", facultatif"
		}
		v := c.ReadLine(fmt.Sprintf("  %s (%s%s) : ", k, hint, opt))
		if v == "" {
			continue
		}
		switch typ {
		case "integer":
			if i, err := strconv.Atoi(v); err == nil {
				in[k] = float64(i)
			}
		case "array":
			var arr []any
			for _, x := range strings.Split(v, ",") {
				if x = strings.TrimSpace(x); x != "" {
					arr = append(arr, x)
				}
			}
			in[k] = arr
		default:
			in[k] = v
		}
	}
	return in
}

func pretty(s string) string {
	var v any
	if json.Unmarshal([]byte(s), &v) != nil {
		return s
	}
	b, _ := json.MarshalIndent(v, "  ", "  ")
	return "  " + string(b)
}

// ---------------------------------------------------------------- divers

func setKey() {
	fmt.Println("\nLa clé API est chiffrée dans config.json avec un mot de passe (AES-256-GCM).")
	key := c.ReadPassword("Clé API Anthropic (sk-ant-…) : ")
	if !strings.HasPrefix(key, "sk-ant-") {
		fmt.Println(c.Red + "Format de clé inattendu, abandon." + c.Reset)
		return
	}
	p1 := c.ReadPassword("Mot de passe (8 caractères min.) : ")
	if len(p1) < 8 {
		fmt.Println(c.Red + "Mot de passe trop court." + c.Reset)
		return
	}
	if p1 != c.ReadPassword("Confirmer le mot de passe : ") {
		fmt.Println(c.Red + "Les mots de passe ne correspondent pas." + c.Reset)
		return
	}
	if err := cfg.SetKey(key, p1); err != nil {
		fmt.Println(c.Red + err.Error() + c.Reset)
		return
	}
	fmt.Println(c.Green + "Clé enregistrée." + c.Reset)
}

// runOne lance un seul outil : mitsabo run get_folder_sizes path=D:\
func runOne(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage : mitsabo run OUTIL [clé=valeur…]")
		return 2
	}
	t, ok := tools.Get(args[0])
	if !ok {
		fmt.Fprintln(os.Stderr, "outil inconnu : "+args[0])
		return 2
	}
	in := map[string]any{}
	props, _ := t.Schema["properties"].(map[string]any)
	for _, kv := range args[1:] {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		p, _ := props[k].(map[string]any)
		switch p["type"] {
		case "integer":
			if i, err := strconv.Atoi(v); err == nil {
				in[k] = float64(i)
			}
		case "array":
			var arr []any
			for _, x := range strings.Split(v, ",") {
				arr = append(arr, x)
			}
			in[k] = arr
		case "boolean":
			in[k] = v == "true" || v == "oui" || v == "1"
		default:
			in[k] = v
		}
	}
	s := newSession()
	defer s.Close()
	ctx, cancel := interruptible()
	defer cancel()
	call := s.Exec(ctx, t.Name, in, consoleUI{}.Confirm)
	fmt.Println(call.Output)
	if call.Status != "ok" {
		fmt.Fprintf(os.Stderr, "%s : %s %s\n", call.Status, call.Error, "")
		return 1
	}
	return 0
}

func listTools() {
	for _, t := range tools.All() {
		kind := "lecture"
		if t.Kind == tools.Action {
			kind = "action "
		}
		fmt.Printf("%-24s [%s] %s\n", t.Name, kind, t.Label)
	}
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len([]rune(s)) > n {
		return string([]rune(s)[:n]) + "…"
	}
	return s
}

// ---------------------------------------------------------------- logiciels

// installApps : menu d'installation des logiciels courants.
func installApps() {
	s := newSession()
	defer s.Close()
	ctx, cancel := interruptible()
	st := s.Exec(ctx, "get_apps_status", nil, nil)
	cancel()
	var status struct {
		Apps []struct {
			ID        string `json:"id"`
			Installed bool   `json:"installed"`
			Version   string `json:"version"`
			Cached    bool   `json:"cached"`
		} `json:"apps"`
	}
	_ = json.Unmarshal([]byte(st.Output), &status)
	state := map[string]string{}
	for _, a := range status.Apps {
		t := c.Dim + "non installé" + c.Reset
		if a.Installed {
			t = c.Green + "installé " + a.Version + c.Reset
		}
		if a.Cached {
			t += c.Dim + " · installeur sur la clé" + c.Reset
		}
		state[a.ID] = t
	}
	fmt.Println("\n" + c.Bold + "Installer des logiciels" + c.Reset + c.Dim + "  (site officiel de l'éditeur, signature vérifiée, installation silencieuse)" + c.Reset)
	for i, a := range tools.Apps {
		fmt.Printf("  %d. %-18s %s\n", i+1, a.Name, state[a.ID])
	}
	fmt.Println("  T. Tous    P. Préparer la clé (télécharger sans installer)    0. Retour")
	ch := strings.ToUpper(strings.TrimSpace(c.ReadLine("\nNuméros séparés par des virgules (ex. 1,2,4) : ")))
	if ch == "" || ch == "0" {
		return
	}
	tool := "install_apps"
	if strings.HasPrefix(ch, "P") {
		tool = "download_app_installers"
		ch = strings.ToUpper(strings.TrimSpace(c.ReadLine("Logiciels à télécharger (numéros ou T) : ")))
	}
	var ids []any
	if ch == "T" {
		for _, a := range tools.Apps {
			ids = append(ids, a.ID)
		}
	} else {
		for _, p := range strings.Split(ch, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err == nil && n >= 1 && n <= len(tools.Apps) {
				ids = append(ids, tools.Apps[n-1].ID)
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	ctx, cancel = interruptible()
	defer cancel()
	call := s.Exec(ctx, tool, map[string]any{"apps": ids}, consoleUI{}.Confirm)
	printStatus(call)
	var res struct {
		Results []struct {
			Name, Status, Version, Error string
			FromCache                    bool `json:"from_cache"`
		} `json:"results"`
	}
	if json.Unmarshal([]byte(call.Output), &res) == nil {
		for _, r := range res.Results {
			col := c.Green
			if r.Status == "échec" {
				col = c.Red
			}
			line := fmt.Sprintf("  %-18s %s%s%s %s", r.Name, col, r.Status, c.Reset, r.Version)
			if r.FromCache {
				line += c.Dim + " (installeur de la clé)" + c.Reset
			}
			if r.Error != "" {
				line += "\n      " + c.Dim + r.Error + c.Reset
			}
			fmt.Println(line)
		}
	} else if call.Output != "" {
		fmt.Println(pretty(call.Output))
	}
}
