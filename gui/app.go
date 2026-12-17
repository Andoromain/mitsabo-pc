package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/agent"
	"github.com/Andoromain/mitsabo-pc/internal/config"
	"github.com/Andoromain/mitsabo-pc/internal/live"
	"github.com/Andoromain/mitsabo-pc/internal/report"
	"github.com/Andoromain/mitsabo-pc/internal/session"
	"github.com/Andoromain/mitsabo-pc/internal/sysinternals"
	"github.com/Andoromain/mitsabo-pc/internal/tools"
	"github.com/Andoromain/mitsabo-pc/internal/winmcp"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

// version est remplacée à la compilation par le workflow de release.
var version = "0.2.0"

// App est l'objet exposé au frontend (window.go.main.App).
type App struct {
	ctx     context.Context
	baseDir string
	cfg     *config.Config
	sampler live.Sampler

	mu      sync.Mutex
	sess    *session.Session
	apiKey  string
	ag      *agent.Agent
	agBusy  atomic.Bool
	cancel  context.CancelFunc
	diagRun atomic.Bool

	confirmMu sync.Mutex
	confirmID int
	pending   map[int]chan bool

	// Windows-MCP : lancé une fois au premier message à l'agent, gardé
	// jusqu'à la fermeture de l'application (relancé s'il s'est arrêté).
	wmMu    sync.Mutex
	wm      *winmcp.Server
	wmTried bool
}

// NewApp prépare l'application.
func NewApp() *App {
	a := &App{baseDir: exeDir(), pending: map[int]chan bool{}}
	a.cfg, _ = config.Load(a.baseDir)
	a.sess = a.newSession(a.cfg.DryRun)
	return a
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sess != nil {
		a.sess.Close()
	}
	a.wmMu.Lock()
	a.wm.Close()
	a.wmMu.Unlock()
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

func (a *App) newSession(dry bool) *session.Session {
	s := session.New(a.baseDir, dry)
	s.OnInfo = func(msg string) { a.emit("info", msg) }
	return s
}

func (a *App) emit(name string, data ...any) {
	if a.ctx != nil {
		wr.EventsEmit(a.ctx, name, data...)
	}
}

func (a *App) session() *session.Session {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sess
}

// ------------------------------------------------------------------ infos

// AppInfo : informations générales pour l'en-tête.
type AppInfo struct {
	Version  string `json:"version"`
	Machine  string `json:"machine"`
	DryRun   bool   `json:"dry_run"`
	Windows  bool   `json:"windows"`
	BaseDir  string `json:"base_dir"`
	Model    string `json:"model"`
	HasKey   bool   `json:"has_key"`
	EnvKey   bool   `json:"env_key"`
	Unlocked bool   `json:"unlocked"`
	AutoDiag bool   `json:"auto_diag"` // option --diag : diagnostic lancé à l'ouverture
}

// Info renvoie l'état général de l'application.
func (a *App) Info() AppInfo {
	s := a.session()
	a.mu.Lock()
	unlocked := a.apiKey != ""
	a.mu.Unlock()
	return AppInfo{
		Version: version, Machine: s.Machine, DryRun: s.DryRun, Windows: runtime.GOOS == "windows",
		BaseDir: a.baseDir, Model: a.cfg.Model, HasKey: a.cfg.HasKey(),
		EnvKey: os.Getenv("ANTHROPIC_API_KEY") != "", Unlocked: unlocked || os.Getenv("ANTHROPIC_API_KEY") != "",
		AutoDiag: hasArg("--diag"),
	}
}

// Live renvoie une mesure instantanée CPU / RAM / disque (appelée chaque seconde).
func (a *App) Live() live.Sample { return a.sampler.Read() }

// ToolInfo décrit un outil pour l'interface.
type ToolInfo struct {
	Name        string         `json:"name"`
	Label       string         `json:"label"`
	Description string         `json:"description"`
	Action      bool           `json:"action"`
	Schema      map[string]any `json:"schema"`
}

// Tools liste les outils disponibles.
func (a *App) Tools() []ToolInfo {
	var out []ToolInfo
	for _, t := range tools.All() {
		out = append(out, ToolInfo{t.Name, t.Label, t.Description, t.Kind == tools.Action, t.Schema})
	}
	return out
}

// ------------------------------------------------------------------ outils

// DiagTools liste les outils du diagnostic complet, dans l'ordre.
func (a *App) DiagTools() []ToolInfo {
	var out []ToolInfo
	for _, n := range tools.DiagnosticSet {
		if t, ok := tools.Get(n); ok {
			out = append(out, ToolInfo{t.Name, t.Label, t.Description, false, t.Schema})
		}
	}
	return out
}

// ToolResult : résultat d'un outil, avec la sortie JSON décodée.
type ToolResult struct {
	Tool     string  `json:"tool"`
	Label    string  `json:"label"`
	Status   string  `json:"status"`
	Error    string  `json:"error,omitempty"`
	Warning  string  `json:"warning,omitempty"`
	Data     any     `json:"data"`
	Duration float64 `json:"duration"`
}

func toResult(c session.Call) ToolResult {
	r := ToolResult{Tool: c.Tool, Label: c.Label, Status: c.Status, Error: c.Error, Duration: c.Duration}
	var v any
	if json.Unmarshal([]byte(c.Output), &v) == nil {
		r.Data = v
	} else {
		r.Data = c.Output
	}
	// Résultat enveloppé par la session (avertissement du point de restauration).
	if m, ok := v.(map[string]any); ok {
		if w, ok := m["warning"].(string); ok {
			if inner, ok := m["result"]; ok {
				r.Warning, r.Data, v = w, inner, inner
			}
		}
	}
	if m, ok := v.(map[string]any); ok && r.Error == "" {
		if e, ok := m["error"].(string); ok {
			r.Error = e
		}
	}
	return r
}

// RunTool lance un outil. Pour une action, l'interface a déjà demandé la
// confirmation au technicien (boîte de dialogue) : elle est donc acquise.
func (a *App) RunTool(name string, input map[string]any) ToolResult {
	c := a.session().Exec(context.Background(), name, input, func(*tools.Tool, map[string]any) bool { return true })
	return toResult(c)
}

// Cached renvoie le dernier résultat connu d'un outil de lecture (sans relancer).
func (a *App) Cached(name string) any {
	raw, ok := a.session().LatestCopy()[name]
	if !ok {
		return nil
	}
	var v any
	_ = json.Unmarshal([]byte(raw), &v)
	return v
}

// DiagSummary : constats, score et mesures clés.
type DiagSummary struct {
	Alerts  []report.Alert `json:"alerts"`
	Score   *int           `json:"score"` // nil tant qu'aucune mesure n'a été faite
	Metrics report.Metrics `json:"metrics"`
	Done    []string       `json:"done"`
}

// Summary analyse les résultats connus.
func (a *App) Summary() DiagSummary {
	latest := a.session().LatestCopy()
	alerts, met := report.Analyze(latest)
	if alerts == nil {
		alerts = []report.Alert{}
	}
	var done []string
	for k := range latest {
		done = append(done, k)
	}
	sum := DiagSummary{Alerts: alerts, Metrics: met, Done: done}
	if len(latest) > 0 {
		sc := report.Score(alerts)
		sum.Score = &sc
	}
	return sum
}

// RunDiagnostic lance le diagnostic complet en tâche de fond.
// Événements : diag:start, diag:progress (ToolResult + index), diag:done (DiagSummary).
func (a *App) RunDiagnostic() error {
	if !a.diagRun.CompareAndSwap(false, true) {
		return errors.New("un diagnostic est déjà en cours")
	}
	go func() {
		defer a.diagRun.Store(false)
		a.emit("diag:start", len(tools.DiagnosticSet))
		for i, name := range tools.DiagnosticSet {
			t, _ := tools.Get(name)
			a.emit("diag:step", map[string]any{"index": i, "tool": name, "label": t.Label})
			c := a.session().Exec(context.Background(), name, nil, nil)
			a.emit("diag:progress", map[string]any{"index": i, "result": toResult(c)})
		}
		a.emit("diag:done", a.Summary())
	}()
	return nil
}

// ------------------------------------------------------------------ rapports

// SaveReport enregistre le rapport HTML de la session et renvoie son chemin.
func (a *App) SaveReport() (string, error) {
	return report.Save(a.session(), "Interface graphique")
}

// History renvoie les interventions précédentes sur ce PC.
func (a *App) History() []report.Snapshot {
	h := report.LoadHistory(a.baseDir, a.session().Machine)
	if h == nil {
		return []report.Snapshot{}
	}
	return h
}

// ReportFiles liste les rapports HTML de ce PC.
func (a *App) ReportFiles() []string {
	files, _ := filepath.Glob(filepath.Join(report.MachineDir(a.baseDir, a.session().Machine), "*.html"))
	return files
}

// OpenPath ouvre un fichier ou un dossier avec l'explorateur Windows.
func (a *App) OpenPath(p string) error {
	if p == "" {
		p = report.MachineDir(a.baseDir, a.session().Machine)
		_ = os.MkdirAll(p, 0o755)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return err
	}
	// N'ouvrir que ce qui se trouve sur la clé (rapports, logs).
	if !strings.HasPrefix(strings.ToLower(abs), strings.ToLower(a.baseDir)) {
		return errors.New("chemin hors du dossier Mitsabo")
	}
	if runtime.GOOS != "windows" {
		return errors.New("disponible sous Windows uniquement")
	}
	return exec.Command("explorer.exe", abs).Start()
}

// NewIntervention démarre une nouvelle session (les résultats précédents sont effacés de l'écran).
func (a *App) NewIntervention() {
	a.mu.Lock()
	defer a.mu.Unlock()
	dry := a.sess.DryRun
	a.sess.Close()
	a.sess = a.newSession(dry)
	a.ag = nil
}

// SetDryRun active ou désactive le mode simulation.
func (a *App) SetDryRun(on bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.sess.DryRun = on
	a.cfg.DryRun = on
	_ = a.cfg.Save()
	a.ag = nil
}

// ------------------------------------------------------------------ clé API

// SetKey chiffre et enregistre la clé API.
func (a *App) SetKey(key, password string) error {
	key = strings.TrimSpace(key)
	if !strings.HasPrefix(key, "sk-ant-") {
		return errors.New("format de clé inattendu (sk-ant-…)")
	}
	if len(password) < 8 {
		return errors.New("mot de passe trop court (8 caractères minimum)")
	}
	if err := a.cfg.SetKey(key, password); err != nil {
		return err
	}
	a.mu.Lock()
	a.apiKey = key
	a.ag = nil
	a.mu.Unlock()
	return nil
}

// Unlock déchiffre la clé API pour la session.
func (a *App) Unlock(password string) error {
	k, err := a.cfg.Key(password)
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.apiKey = k
	a.ag = nil
	a.mu.Unlock()
	return nil
}

// SetModel change le modèle utilisé par l'agent.
func (a *App) SetModel(model string) error {
	model = strings.TrimSpace(model)
	if model == "" {
		return errors.New("modèle vide")
	}
	a.cfg.Model = model
	a.mu.Lock()
	a.ag = nil
	a.mu.Unlock()
	return a.cfg.Save()
}

// ------------------------------------------------------------------ agent

// guiUI relaie l'agent vers le frontend par événements.
type guiUI struct{ a *App }

func (u guiUI) Assistant(text string) { u.a.emit("agent:text", text) }
func (u guiUI) Info(msg string)       { u.a.emit("agent:info", msg) }
func (u guiUI) ToolStart(t *tools.Tool, in map[string]any) {
	u.a.emit("agent:tool-start", map[string]any{"tool": t.Name, "label": t.Label, "action": t.Kind == tools.Action, "input": in})
}
func (u guiUI) ToolEnd(c session.Call) { u.a.emit("agent:tool-end", toResult(c)) }

// Confirm envoie une demande au frontend et attend la réponse (AgentConfirm).
func (u guiUI) Confirm(t *tools.Tool, in map[string]any) bool {
	a := u.a
	a.confirmMu.Lock()
	a.confirmID++
	id := a.confirmID
	ch := make(chan bool, 1)
	a.pending[id] = ch
	a.confirmMu.Unlock()
	a.emit("agent:confirm", map[string]any{"id": id, "tool": t.Name, "label": t.Label, "description": t.Description, "input": in, "long": t.Timeout >= 10*time.Minute})
	ok := <-ch
	a.confirmMu.Lock()
	delete(a.pending, id)
	a.confirmMu.Unlock()
	return ok
}

// AgentConfirm transmet la réponse du technicien à une demande d'action.
func (a *App) AgentConfirm(id int, ok bool) {
	a.confirmMu.Lock()
	ch := a.pending[id]
	a.confirmMu.Unlock()
	if ch != nil {
		ch <- ok
	}
}

func (a *App) agentReady() (*agent.Agent, error) {
	a.mu.Lock()
	if a.ag != nil {
		ag := a.ag
		a.mu.Unlock()
		return ag, nil
	}
	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		key = a.apiKey
	}
	a.mu.Unlock()
	if key == "" {
		return nil, errors.New("clé API verrouillée")
	}
	// Démarrage de Windows-MCP hors du verrou : il peut prendre plusieurs minutes.
	wm := a.windowsMCP()

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ag != nil {
		return a.ag, nil
	}
	skills := agent.LoadSkills(filepath.Join(a.baseDir, "skills"))
	client := &agent.Client{APIKey: key, Model: a.cfg.Model, MaxTokens: a.cfg.MaxTokens}
	s := a.sess
	if wm != nil {
		s.AddTools(wm.Tools...)
	}
	a.ag = agent.New(client, s, skills, guiUI{a}, func() string { return report.HistoryText(a.baseDir, s.Machine) })
	return a.ag, nil
}

// windowsMCP lance Windows-MCP au premier appel (et le relance s'il s'est
// arrêté). nil : indisponible, l'agent garde ses outils intégrés.
func (a *App) windowsMCP() *winmcp.Server {
	a.wmMu.Lock()
	defer a.wmMu.Unlock()
	if a.wm != nil {
		select {
		case <-a.wm.Client.Done():
			a.wm.Close()
			a.wm, a.wmTried = nil, false
		default:
			return a.wm
		}
	}
	if a.wmTried {
		return nil
	}
	a.wmTried = true
	w := a.cfg.WindowsMCP
	if !w.On() || (runtime.GOOS != "windows" && w.Command == "") {
		return nil
	}
	info := func(msg string) { a.emit("agent:info", msg) }
	srv, err := winmcp.Start(context.Background(), a.baseDir, version, w, info)
	if err != nil {
		info("Windows-MCP indisponible, l'agent continue avec ses outils intégrés : " + err.Error())
		return nil
	}
	info(fmt.Sprintf("Windows-MCP prêt : %d outils (écran, souris, clavier, fenêtres).", len(srv.Tools)))
	a.wm = srv
	return srv
}

// AgentSend envoie un message à l'agent (traitement en tâche de fond).
// Événements : agent:text, agent:tool-start, agent:tool-end, agent:confirm, agent:info, agent:done, agent:error.
func (a *App) AgentSend(text string) error {
	ag, err := a.agentReady()
	if err != nil {
		return err
	}
	if !a.agBusy.CompareAndSwap(false, true) {
		return errors.New("l'agent travaille déjà")
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.cancel = cancel
	a.mu.Unlock()
	go func() {
		defer a.agBusy.Store(false)
		defer cancel()
		if err := ag.Send(ctx, text); err != nil {
			a.emit("agent:error", err.Error())
		}
		a.emit("agent:done", map[string]int{"in": ag.Usage.In, "out": ag.Usage.Out})
	}()
	return nil
}

// AgentBusy indique si l'agent est en train de répondre (l'interface s'en
// sert pour resynchroniser son indicateur en revenant sur la page).
func (a *App) AgentBusy() bool { return a.agBusy.Load() }

// AgentStop interrompt l'étape en cours (les confirmations en attente sont refusées).
func (a *App) AgentStop() {
	a.mu.Lock()
	if a.cancel != nil {
		a.cancel()
	}
	a.mu.Unlock()
	a.confirmMu.Lock()
	for id, ch := range a.pending {
		select {
		case ch <- false:
		default:
		}
		delete(a.pending, id)
	}
	a.confirmMu.Unlock()
}

// AgentReport demande la synthèse à l'agent et enregistre le rapport.
func (a *App) AgentReport() (map[string]string, error) {
	ag, err := a.agentReady()
	if err != nil {
		return nil, err
	}
	sum, err := ag.Summarize(context.Background())
	if err != nil {
		return nil, fmt.Errorf("synthèse impossible : %w", err)
	}
	s := a.session()
	s.Summary = sum
	p, err := report.Save(s, "Intervention avec agent IA")
	if err != nil {
		return nil, err
	}
	return map[string]string{"summary": sum, "path": p}, nil
}

func hasArg(a string) bool {
	for _, x := range os.Args[1:] {
		if x == a {
			return true
		}
	}
	return false
}

// SysTools liste les outils Sysinternals graphiques que l'interface peut ouvrir.
func (a *App) SysTools() []map[string]any {
	var out []map[string]any
	for name, desc := range sysinternals.GUITools {
		out = append(out, map[string]any{"name": name, "description": desc, "available": sysinternals.Exe(a.baseDir, name) != "", "essential": sysinternals.Essential(name)})
	}
	return out
}

// LaunchSysinternals ouvre un outil graphique Sysinternals (liste blanche).
func (a *App) LaunchSysinternals(name string) error {
	if _, ok := sysinternals.GUITools[name]; !ok {
		return errors.New("outil non autorisé")
	}
	exe := sysinternals.Exe(a.baseDir, name)
	if exe == "" {
		return errors.New("outil absent : installer d'abord la suite Sysinternals")
	}
	return exec.Command(exe, "-accepteula").Start()
}
