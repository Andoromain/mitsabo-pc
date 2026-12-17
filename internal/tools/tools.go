// Package tools contient les outils de diagnostic (lecture) et de correction
// (action) utilisés par l'agent, le diagnostic rapide et la future GUI.
package tools

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/ps"
)

//go:embed scripts/*.ps1
var scripts embed.FS

// Kind distingue les outils en lecture seule des actions qui modifient le PC.
type Kind int

const (
	Read   Kind = iota // exécuté sans confirmation
	Action             // confirmation obligatoire du technicien
)

// Tool décrit un outil exposé au modèle.
type Tool struct {
	Name        string
	Label       string // libellé court en français (console, GUI, rapport)
	Description string // description lue par le modèle
	Kind        Kind
	Schema      map[string]any
	Timeout     time.Duration
	// NoRestore : action qui ne modifie pas le système (téléchargement sur
	// la clé, mesure) : pas de point de restauration automatique avant.
	NoRestore bool
	// Group regroupe des actions accordées une seule fois par intervention
	// (ex. GroupPilotage pour la souris et le clavier de Windows-MCP).
	Group    string
	script   string
	validate func(in map[string]any) error
	native   func(ctx context.Context, in map[string]any) (string, error)
	rich     func(ctx context.Context, in map[string]any) (string, []Image, error)
}

// GroupPilotage : souris, clavier et fenêtres pilotés par Windows-MCP.
const GroupPilotage = "pilotage"

// Image est une image renvoyée par un outil (capture d'écran).
type Image struct {
	MediaType string // ex. image/png
	Data      string // base64
}

// External crée un outil fourni hors de ce paquet (serveur MCP). Il n'est
// pas ajouté au registre : la session qui l'utilise le garde (Session.AddTools).
func External(name, label, desc string, kind Kind, schema map[string]any, timeout time.Duration,
	run func(ctx context.Context, in map[string]any) (string, []Image, error)) *Tool {
	if schema == nil {
		schema = obj(nil)
	}
	if timeout == 0 {
		timeout = 90 * time.Second
	}
	return &Tool{Name: name, Label: label, Description: desc, Kind: kind, Schema: schema, Timeout: timeout, rich: run}
}

// RunRich exécute l'outil et renvoie aussi ses images éventuelles.
func (t *Tool) RunRich(ctx context.Context, in map[string]any) (string, []Image, error) {
	if t.rich != nil {
		if in == nil {
			in = map[string]any{}
		}
		return t.rich(ctx, in)
	}
	out, err := t.Run(ctx, in)
	return out, nil, err
}

// Run exécute l'outil et renvoie un texte (JSON le plus souvent).
func (t *Tool) Run(ctx context.Context, in map[string]any) (string, error) {
	if in == nil {
		in = map[string]any{}
	}
	if t.validate != nil {
		if err := t.validate(in); err != nil {
			return "", fmt.Errorf("paramètres invalides : %w", err)
		}
	}
	if t.native != nil {
		return t.native(ctx, in)
	}
	body, err := scripts.ReadFile("scripts/" + t.script)
	if err != nil {
		return "", err
	}
	return ps.RunScript(ctx, string(body), in, t.Timeout)
}

var registry = map[string]*Tool{}

var cleanTargets = []string{"user_temp", "windows_temp", "wu_cache", "delivery_opt", "thumbnails", "error_reports", "browser_cache", "minidumps", "recycle_bin"}

func register(t *Tool) {
	if t.Schema == nil {
		t.Schema = obj(nil)
	}
	if t.Timeout == 0 {
		t.Timeout = 90 * time.Second
	}
	registry[t.Name] = t
}

// Get renvoie un outil par son nom.
func Get(name string) (*Tool, bool) {
	t, ok := registry[name]
	return t, ok
}

// All renvoie les outils triés : lecture d'abord, puis actions.
func All() []*Tool {
	out := make([]*Tool, 0, len(registry))
	for _, t := range registry {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// DiagnosticSet : outils lancés par le diagnostic rapide, dans l'ordre.
var DiagnosticSet = []string{
	"get_system_info", "get_top_processes", "get_startup_items", "get_disk_info",
	"get_cleanup_estimate", "get_event_errors", "get_failed_services",
	"get_boot_performance", "get_updates_security", "get_power_plan", "get_network_info",
}

// ---------- helpers de schéma et de validation ----------

func obj(props map[string]any, required ...string) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
func integer(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}

func getString(in map[string]any, k string) string {
	v, _ := in[k].(string)
	return strings.TrimSpace(v)
}

func getInt(in map[string]any, k string) (int, bool) {
	switch v := in[k].(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case json.Number:
		i, err := v.Int64()
		return int(i), err == nil
	}
	return 0, false
}

var (
	reGUID    = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	reDrive   = regexp.MustCompile(`^[A-Za-z]:$`)
	reService = regexp.MustCompile(`^[A-Za-z0-9_.\-$]{1,80}$`)
	reProc    = regexp.MustCompile(`#\d+$`)
)

// Processus et services qu'aucune action ne doit toucher.
var protectedProcs = map[string]bool{
	"system": true, "smss": true, "csrss": true, "wininit": true, "winlogon": true,
	"services": true, "lsass": true, "svchost": true, "fontdrvhost": true, "dwm": true,
	"registry": true, "memory compression": true, "secure system": true, "lsaiso": true,
	"msmpeng": true, "mitsabo": true,
}

var protectedServices = map[string]bool{
	"rpcss": true, "dcomlaunch": true, "rpceptmapper": true, "lsm": true, "samss": true,
	"eventlog": true, "plugplay": true, "power": true, "winmgmt": true, "brokerinfrastructure": true,
	"systemeventsbroker": true, "windefend": true, "mpssvc": true, "bfe": true, "cryptsvc": true,
}

// NormalizeProcName enlève « .exe » et le suffixe « #n » des compteurs de perf.
func NormalizeProcName(n string) string {
	n = strings.TrimSpace(n)
	n = reProc.ReplaceAllString(n, "")
	n = strings.TrimSuffix(strings.TrimSuffix(n, ".exe"), ".EXE")
	return n
}

func init() {
	// ---------------- LECTURE ----------------
	register(&Tool{Name: "get_system_info", Label: "Informations système", Kind: Read, script: "system_info.ps1",
		Description: "Infos générales : Windows (version, build), modèle, CPU, RAM totale/libre/% utilisée, GPU, uptime, droits admin. À appeler en premier."})
	register(&Tool{Name: "get_top_processes", Label: "Processus gourmands", Kind: Read, script: "top_processes.ps1",
		Description: "Processus les plus gourmands, mesurés sur 1 s : listes by_cpu (% CPU total), by_ram (mémoire privée en Mo), by_io (Ko/s disque+réseau). Contient pid et chemin de l'exécutable.",
		Schema:      obj(map[string]any{"limit": integer("Nombre de processus par liste (défaut 15)")})})
	register(&Tool{Name: "get_startup_items", Label: "Programmes au démarrage", Kind: Read, script: "startup_items.ps1",
		Description: "Programmes lancés au démarrage de la session (Run, dossier Démarrage) avec leur état activé/désactivé, et tâches planifiées tierces déclenchées à l'ouverture de session ou au boot."})
	register(&Tool{Name: "get_disk_info", Label: "Disques", Kind: Read, script: "disk_info.ps1",
		Description: "Volumes (espace libre Go et %), disques physiques (HDD/SSD, bus, santé, température, usure, erreurs lecture/écriture, heures) et prédiction de panne SMART."})
	register(&Tool{Name: "get_cleanup_estimate", Label: "Espace récupérable", Kind: Read, script: "cleanup_estimate.ps1",
		Description: "Taille en Mo des fichiers temporaires utilisateur, temporaires Windows, cache Windows Update et corbeille, avant un nettoyage."})
	register(&Tool{Name: "get_event_errors", Label: "Erreurs du journal", Kind: Read, script: "event_errors.ps1", Timeout: 2 * time.Minute,
		Description: "Erreurs et événements critiques des journaux Système et Application, regroupés par source/ID avec compteur, plus un compte des événements graves sur 30 jours (arrêts brutaux, écrans bleus, erreurs disque, corruption NTFS).",
		Schema:      obj(map[string]any{"days": integer("Période en jours (défaut 7)")})})
	register(&Tool{Name: "get_failed_services", Label: "Services arrêtés", Kind: Read, script: "failed_services.ps1",
		Description: "Services en démarrage automatique qui ne tournent pas, avec code de sortie."})
	register(&Tool{Name: "get_boot_performance", Label: "Performance du démarrage", Kind: Read, script: "boot_performance.ps1",
		Description: "Durée des derniers démarrages (s) et applications/pilotes/services identifiés par Windows comme ralentissant le démarrage (temps de dégradation en ms). Indique si le démarrage rapide est actif."})
	register(&Tool{Name: "get_network_info", Label: "Réseau", Kind: Read, script: "network_info.ps1",
		Description: "Cartes réseau actives, configuration IP/passerelle/DNS, ping passerelle et 1.1.1.1, temps de résolution DNS, proxy."})
	register(&Tool{Name: "get_updates_security", Label: "Mises à jour et sécurité", Kind: Read, script: "updates_security.ps1",
		Description: "Dernière mise à jour Windows installée, redémarrage en attente, état du service Windows Update, état de Microsoft Defender et antivirus installés."})
	register(&Tool{Name: "get_power_plan", Label: "Mode d'alimentation", Kind: Read, script: "power_plan.ps1",
		Description: "Modes d'alimentation disponibles (GUID), mode actif, présence d'une batterie."})
	register(&Tool{Name: "get_installed_programs", Label: "Programmes installés", Kind: Read, script: "installed_programs.ps1",
		Description: "Liste des programmes installés (nom, version, éditeur, date, taille). Utile pour repérer logiciels inutiles, plusieurs antivirus, barres d'outils."})

	// ---------------- ACTIONS ----------------
	register(&Tool{Name: "create_restore_point", Label: "Créer un point de restauration", Kind: Action, script: "create_restore_point.ps1", Timeout: 5 * time.Minute,
		Description: "Crée un point de restauration système. Fait automatiquement avant la première action de la session ; inutile de l'appeler soi-même sauf demande.",
		Schema:      obj(map[string]any{"description": str("Libellé du point de restauration")})})
	register(&Tool{Name: "kill_process", Label: "Arrêter un processus", Kind: Action, script: "kill_process.ps1",
		Description: "Arrête de force un processus. Le nom doit correspondre au PID (protection contre la réutilisation de PID). Les processus système critiques sont refusés. Effet temporaire : le programme peut se relancer.",
		Schema:      obj(map[string]any{"pid": integer("PID du processus"), "name": str("Nom du processus, tel que renvoyé par get_top_processes")}, "pid", "name"),
		validate: func(in map[string]any) error {
			pid, ok := getInt(in, "pid")
			if !ok || pid <= 4 {
				return fmt.Errorf("pid invalide")
			}
			name := NormalizeProcName(getString(in, "name"))
			if name == "" {
				return fmt.Errorf("nom manquant")
			}
			if protectedProcs[strings.ToLower(name)] {
				return fmt.Errorf("processus système protégé : %s", name)
			}
			in["name"] = name
			return nil
		}})
	startupSchema := obj(map[string]any{"name": str("Nom exact de l'élément, tel que renvoyé par get_startup_items")}, "name")
	startupValidate := func(enabled bool) func(map[string]any) error {
		return func(in map[string]any) error {
			if getString(in, "name") == "" {
				return fmt.Errorf("nom manquant")
			}
			in["enabled"] = enabled
			return nil
		}
	}
	register(&Tool{Name: "disable_startup_item", Label: "Désactiver au démarrage", Kind: Action, script: "set_startup_item.ps1",
		Description: "Désactive un programme au démarrage, comme le Gestionnaire des tâches (réversible avec enable_startup_item, rien n'est supprimé).",
		Schema:      startupSchema, validate: startupValidate(false)})
	register(&Tool{Name: "enable_startup_item", Label: "Réactiver au démarrage", Kind: Action, script: "set_startup_item.ps1",
		Description: "Réactive un programme au démarrage précédemment désactivé.",
		Schema:      startupSchema, validate: startupValidate(true)})
	register(&Tool{Name: "clean_temp", Label: "Nettoyer les fichiers temporaires", Kind: Action, script: "clean_temp.ps1", Timeout: 10 * time.Minute,
		Description: "Supprime des fichiers temporaires et des caches. Cibles : user_temp, windows_temp, wu_cache (téléchargements Windows Update), delivery_opt (optimisation de distribution), thumbnails (cache des miniatures), error_reports (rapports d'erreurs Windows), browser_cache (cache Chrome/Edge/Firefox, pas les mots de passe ni l'historique), minidumps (vidages mémoire : à garder tant qu'un écran bleu n'est pas résolu), recycle_bin (corbeille : fichiers de l'utilisateur, uniquement sur demande explicite).",
		Schema:      obj(map[string]any{"targets": map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": cleanTargets}}}, "targets"),
		validate: func(in map[string]any) error {
			arr, ok := in["targets"].([]any)
			if !ok || len(arr) == 0 {
				return fmt.Errorf("targets doit être une liste non vide")
			}
			allowed := map[string]bool{}
			for _, t := range cleanTargets {
				allowed[t] = true
			}
			for _, v := range arr {
				s, _ := v.(string)
				if !allowed[s] {
					return fmt.Errorf("cible inconnue : %v", v)
				}
			}
			return nil
		}})
	register(&Tool{Name: "restart_service", Label: "Redémarrer un service", Kind: Action, script: "restart_service.ps1",
		Description: "Démarre ou redémarre un service Windows (ex. Spooler pour l'impression). Les services système critiques sont refusés.",
		Schema:      obj(map[string]any{"name": str("Nom court du service (pas le nom affiché)")}, "name"),
		validate: func(in map[string]any) error {
			n := getString(in, "name")
			if !reService.MatchString(n) {
				return fmt.Errorf("nom de service invalide")
			}
			if protectedServices[strings.ToLower(n)] {
				return fmt.Errorf("service système protégé : %s", n)
			}
			return nil
		}})
	register(&Tool{Name: "set_power_plan", Label: "Changer le mode d'alimentation", Kind: Action,
		Description: "Active un mode d'alimentation par son GUID (voir get_power_plan).",
		Schema:      obj(map[string]any{"guid": str("GUID du mode d'alimentation")}, "guid"),
		validate: func(in map[string]any) error {
			if !reGUID.MatchString(getString(in, "guid")) {
				return fmt.Errorf("GUID invalide")
			}
			return nil
		},
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := ps.RunNative(ctx, 30*time.Second, "powercfg.exe", "/setactive", getString(in, "guid"))
			return result(err == nil, ps.Tail(out, 5), err), nil
		}})
	register(&Tool{Name: "run_sfc", Label: "Vérifier les fichiers système (SFC)", Kind: Action, Timeout: 60 * time.Minute,
		Description: "Lance sfc /scannow : vérifie et répare les fichiers système protégés. Durée 10 à 30 min. À faire après run_dism si des fichiers système sont suspects.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := ps.RunNative(ctx, 60*time.Minute, "sfc.exe", "/scannow")
			return result(err == nil, ps.Tail(out, 12), err), nil
		}})
	register(&Tool{Name: "run_dism", Label: "Réparer l'image Windows (DISM)", Kind: Action, Timeout: 60 * time.Minute,
		Description: "Lance DISM /Online /Cleanup-Image /RestoreHealth : répare le magasin de composants Windows (connexion Internet conseillée). Durée 10 à 40 min. À lancer avant run_sfc.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := ps.RunNative(ctx, 60*time.Minute, "dism.exe", "/Online", "/Cleanup-Image", "/RestoreHealth")
			return result(err == nil, ps.Tail(out, 10), err), nil
		}})
	register(&Tool{Name: "flush_dns", Label: "Vider le cache DNS", Kind: Action,
		Description: "Vide le cache DNS (ipconfig /flushdns). Sans risque, sans redémarrage.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := ps.RunNative(ctx, 30*time.Second, "ipconfig.exe", "/flushdns")
			return result(err == nil, ps.Tail(out, 3), err), nil
		}})
	register(&Tool{Name: "reset_network", Label: "Réinitialiser la pile réseau", Kind: Action, Timeout: 2 * time.Minute,
		Description: "Réinitialise Winsock et TCP/IP (netsh winsock reset, netsh int ip reset) et vide le DNS. Redémarrage nécessaire. Peut effacer une configuration IP fixe : à réserver aux problèmes réseau persistants.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			var sb strings.Builder
			ok := true
			for _, args := range [][]string{{"winsock", "reset"}, {"int", "ip", "reset"}} {
				out, err := ps.RunNative(ctx, time.Minute, "netsh.exe", args...)
				if err != nil {
					ok = false
				}
				sb.WriteString("netsh " + strings.Join(args, " ") + " : " + ps.Tail(out, 2) + "\n")
			}
			out, _ := ps.RunNative(ctx, 30*time.Second, "ipconfig.exe", "/flushdns")
			sb.WriteString("ipconfig /flushdns : " + ps.Tail(out, 1))
			return result(ok, sb.String()+"\nRedémarrage nécessaire.", nil), nil
		}})
	register(&Tool{Name: "schedule_chkdsk", Label: "Programmer une vérification disque", Kind: Action,
		Description: "Marque le volume pour une vérification complète (chkdsk) au prochain redémarrage (fsutil dirty set). Le redémarrage peut durer longtemps sur un gros HDD.",
		Schema:      obj(map[string]any{"drive": str("Lettre de lecteur, ex. C:")}, "drive"),
		validate: func(in map[string]any) error {
			d := strings.ToUpper(getString(in, "drive"))
			if !reDrive.MatchString(d) {
				return fmt.Errorf("lecteur invalide, format attendu « C: »")
			}
			in["drive"] = d
			return nil
		},
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := ps.RunNative(ctx, 30*time.Second, "fsutil.exe", "dirty", "set", getString(in, "drive"))
			return result(err == nil, ps.Tail(out, 3)+"\nVérification au prochain redémarrage.", err), nil
		}})
}

func result(ok bool, output string, err error) string {
	m := map[string]any{"ok": ok, "output": output}
	if err != nil {
		m["error"] = err.Error()
	}
	b, _ := json.Marshal(m)
	return string(b)
}
