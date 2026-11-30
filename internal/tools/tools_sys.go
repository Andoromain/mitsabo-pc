package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/crashdump"
	"github.com/Andoromain/mitsabo-pc/internal/ps"
	"github.com/Andoromain/mitsabo-pc/internal/sysinternals"
)

var errNoSuite = errors.New("suite Sysinternals absente de la clé : lancer d'abord « sysinternals_install »")

func sysRun(ctx context.Context, tool string, timeout time.Duration, args ...string) (string, error) {
	return sysRunB(ctx, tool, timeout, true, args...)
}

// sysRunB : banner=false pour les outils qui ne connaissent pas -nobanner.
func sysRunB(ctx context.Context, tool string, timeout time.Duration, nobanner bool, args ...string) (string, error) {
	exe := sysinternals.Exe(usbBase(), tool)
	if exe == "" {
		return "", errNoSuite
	}
	pre := []string{"-accepteula"}
	if nobanner {
		pre = append(pre, "-nobanner")
	}
	return ps.RunNative(ctx, timeout, exe, append(pre, args...)...)
}

func init() {
	register(&Tool{Name: "get_sysinternals_status", Label: "Sysinternals : état", Kind: Read,
		Description: "Indique si la suite Microsoft Sysinternals est installée sur la clé (dossier, nombre d'outils, date).",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			return jsonOf(sysinternals.GetStatus(usbBase())), nil
		}})
	register(&Tool{Name: "sysinternals_install", Label: "Installer Sysinternals sur la clé", Kind: Action, Timeout: 15 * time.Minute, NoRestore: true,
		Description: "Télécharge les outils Microsoft Sysinternals depuis le site officiel (download.sysinternals.com) et les installe sur la clé dans tools\\sysinternals. Par défaut les outils essentiels (Autoruns, Sigcheck, Handle, Process Explorer, Process Monitor, TCPView, RAMMap, DiskMon, ZoomIt, ListDLLs, ProcDump, Coreinfo, Streams, PendMoves, PsTools) ; complete=true pour toute la suite (environ 360 Mo). Ne modifie pas le PC. Sert aussi à les mettre à jour.",
		Schema:      obj(map[string]any{"complete": map[string]any{"type": "boolean", "description": "Suite complète (≈ 360 Mo) au lieu des outils essentiels"}}),
		native: func(ctx context.Context, in map[string]any) (string, error) {
			full, _ := in["complete"].(bool)
			st, failed, err := sysinternals.Install(ctx, usbBase(), "", full)
			if err != nil {
				return result(false, strings.Join(failed, "\n"), err), nil
			}
			return jsonOf(map[string]any{"ok": true, "status": st, "failed": failed}), nil
		}})
	register(&Tool{Name: "get_autoruns", Label: "Autoruns : tout ce qui démarre", Kind: Read, Timeout: 8 * time.Minute,
		Description: "Analyse Sysinternals Autoruns (autorunsc) : tous les points de démarrage automatique (Run, services, pilotes, tâches planifiées, extensions de l'Explorateur, navigateurs, WMI…) avec vérification des signatures. Par défaut, les éléments Microsoft sont masqués. Signale les éléments non signés, orphelins ou lancés depuis un dossier temporaire. virustotal=true : vérifie aussi chaque fichier sur VirusTotal (seule l'empreinte SHA est envoyée, Internet requis, plus long). 1 à 5 minutes.",
		Schema: obj(map[string]any{"include_microsoft": map[string]any{"type": "boolean", "description": "Inclure les éléments Microsoft (défaut : non)"},
			"virustotal": map[string]any{"type": "boolean", "description": "Vérifier les empreintes sur VirusTotal (Internet)"}}),
		native: func(ctx context.Context, in map[string]any) (string, error) {
			args := []string{"-a", "*", "-c", "-s"}
			if v, _ := in["virustotal"].(bool); v {
				args = append(args, "-v", "-vt")
			}
			if v, _ := in["include_microsoft"].(bool); !v {
				args = append(args, "-m")
			}
			out, err := sysRun(ctx, "autorunsc", 8*time.Minute, args...)
			if errors.Is(err, errNoSuite) {
				return result(false, "", err), nil
			}
			list, perr := sysinternals.ParseAutoruns(out)
			if perr != nil {
				return result(false, ps.Tail(out, 5), perr), nil
			}
			high, unsigned, orphans := 0, 0, 0
			byCat := map[string]int{}
			for _, e := range list {
				switch {
				case e.Orphan:
					orphans++
				case e.Risk == "élevé":
					high++
					unsigned++
				case e.Risk != "":
					unsigned++
				}
				byCat[e.Category]++
			}
			return jsonOf(map[string]any{"total": len(list), "suspicious_count": high, "unsigned_count": unsigned, "orphan_count": orphans, "by_category": byCat, "entries": list,
				"note": "suspicious_count : non signés lancés depuis AppData, Temp ou ProgramData (à vérifier en priorité). Signature non vérifiée ne veut pas dire virus : beaucoup de petits logiciels ne sont pas signés. Les entrées orphelines (fichier introuvable) sont sans danger."}), nil
		}})
	register(&Tool{Name: "get_unsigned_files", Label: "Sigcheck : fichiers non signés", Kind: Read, Timeout: 12 * time.Minute,
		Description: "Analyse Sysinternals Sigcheck : liste les exécutables et pilotes NON signés d'un dossier (défaut : pilotes de Windows, C:\\Windows\\System32\\drivers). Un pilote non signé y est anormal sur Windows 10/11.",
		Schema:      obj(map[string]any{"path": str("Dossier à analyser"), "recursive": map[string]any{"type": "boolean", "description": "Inclure les sous-dossiers (plus lent)"}}),
		native: func(ctx context.Context, in map[string]any) (string, error) {
			p := getString(in, "path")
			if p == "" {
				p = os.Getenv("SystemRoot") + `\System32\drivers`
			}
			args := []string{"-u", "-e", "-c"}
			if v, _ := in["recursive"].(bool); v {
				args = append(args, "-s")
			}
			out, err := sysRun(ctx, "sigcheck", 12*time.Minute, append(args, p)...)
			if errors.Is(err, errNoSuite) {
				return result(false, "", err), nil
			}
			list, perr := sysinternals.ParseSigcheck(out)
			if perr != nil {
				return result(false, ps.Tail(out, 5), perr), nil
			}
			return jsonOf(map[string]any{"path": p, "unsigned_count": len(list), "files": list}), nil
		}})
	register(&Tool{Name: "find_file_locks", Label: "Handle : qui bloque ce fichier ?", Kind: Read, Timeout: 3 * time.Minute,
		Description: "Sysinternals Handle : trouve les programmes qui gardent ouvert un fichier ou un dossier (erreur « fichier utilisé par un autre programme », clé USB impossible à éjecter). Donne le processus et son PID ; le fermer ensuite avec kill_process si besoin.",
		Schema:      obj(map[string]any{"name": str("Nom ou partie du chemin, ex. rapport.docx ou E:\\")}, "name"),
		validate: func(in map[string]any) error {
			n := getString(in, "name")
			if len(n) < 2 || strings.ContainsAny(n, "\"<>|") {
				return errors.New("nom invalide")
			}
			return nil
		},
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := sysRun(ctx, "handle", 3*time.Minute, getString(in, "name"))
			if errors.Is(err, errNoSuite) {
				return result(false, "", err), nil
			}
			locks := sysinternals.ParseHandle(out)
			return jsonOf(map[string]any{"search": getString(in, "name"), "count": len(locks), "locks": locks}), nil
		}})
}

func init() {
	register(&Tool{Name: "get_printers", Label: "Imprimantes", Kind: Read, script: "printers.ps1",
		Description: "Imprimantes installées (par défaut, pilote, port, état), travaux en attente ou en erreur, état du spouleur et fichiers bloqués dans la file."})
	register(&Tool{Name: "clear_print_queue", Label: "Débloquer la file d'impression", Kind: Action, script: "clear_print_queue.ps1", Timeout: 2 * time.Minute,
		Description: "Arrête le spouleur, supprime tous les travaux d'impression en attente (y compris bloqués) puis le redémarre. Les documents en attente devront être relancés."})
	register(&Tool{Name: "get_update_history", Label: "Historique Windows Update", Kind: Read, script: "update_history.ps1", Timeout: 2 * time.Minute,
		Description: "60 dernières installations de mises à jour : réussites, échecs avec code d'erreur et explication, mises à jour qui échouent à répétition."})
	register(&Tool{Name: "reset_windows_update", Label: "Réparer Windows Update", Kind: Action, script: "reset_windows_update.ps1", Timeout: 5 * time.Minute,
		Description: "Réparation classique de Windows Update quand les mises à jour échouent en boucle : arrêt des services, renommage des caches SoftwareDistribution et catroot2 (conservés en .old), redémarrage des services. À compléter par run_dism et run_sfc."})
	register(&Tool{Name: "get_bitlocker_status", Label: "BitLocker", Kind: Read, script: "bitlocker_status.ps1",
		Description: "Lecture seule : volumes chiffrés par BitLocker, protection active, pourcentage, protecteurs (TPM, mot de passe de récupération). Ne montre jamais la clé. Important avant un changement de BIOS, de carte mère ou de disque."})

	DiagnosticSet = append(DiagnosticSet, "get_update_history", "get_bitlocker_status")
}

func boolIn(in map[string]any, k string) bool { v, _ := in[k].(bool); return v }

// noSuite renvoie le résultat standard quand l'outil manque sur la clé.
func noSuite(out string, err error) (string, bool) {
	if errors.Is(err, errNoSuite) {
		return result(false, "", err), true
	}
	return "", false
}

var reRiskyLoc = regexp.MustCompile(`(?i)\\(AppData|Temp|Users\\Public)\\`)

func init() {
	register(&Tool{Name: "virustotal_check", Label: "VirusTotal : vérifier des fichiers", Kind: Read, Timeout: 20 * time.Minute,
		Description: "Sysinternals Sigcheck + VirusTotal : vérifie un fichier ou les exécutables d'un dossier (défaut : Téléchargements de l'utilisateur) contre plus de 70 antivirus. Seule l'empreinte SHA est envoyée, jamais le fichier. Internet requis. Renvoie les fichiers détectés en premier.",
		Schema:      obj(map[string]any{"path": str("Fichier ou dossier"), "recursive": map[string]any{"type": "boolean", "description": "Inclure les sous-dossiers"}}),
		native: func(ctx context.Context, in map[string]any) (string, error) {
			p := getString(in, "path")
			if p == "" {
				p = filepath.Join(os.Getenv("USERPROFILE"), "Downloads")
			}
			args := []string{"-c", "-e", "-v", "-vt"}
			if boolIn(in, "recursive") {
				args = append(args, "-s")
			}
			out, err := sysRun(ctx, "sigcheck", 20*time.Minute, append(args, p)...)
			if r, ok := noSuite(out, err); ok {
				return r, nil
			}
			list, perr := sysinternals.ParseSigcheckVT(out)
			if perr != nil {
				return result(false, ps.Tail(out, 5), perr), nil
			}
			sort.SliceStable(list, func(i, j int) bool { return vtPos(list[i].VT) > vtPos(list[j].VT) })
			det, low, unknown := 0, 0, 0
			for _, f := range list {
				switch {
				case vtPos(f.VT) >= 3:
					det++
				case vtPos(f.VT) > 0:
					low++
				case f.VT == nil || f.VT.Total == 0:
					unknown++
				}
			}
			if len(list) > 200 {
				list = list[:200]
			}
			vtErr := len(list) > 0
			for _, f := range list {
				if f.VT != nil && (f.VT.Total > 0 || strings.EqualFold(f.VT.Status, "Unknown")) {
					vtErr = false
					break
				}
			}
			if vtErr {
				return result(false, vtStatus(list[0].VT), errors.New("VirusTotal n'a pas répondu (limite de requêtes ou connexion) : réessayer dans quelques minutes")), nil
			}
			return jsonOf(map[string]any{"path": p, "checked": len(list), "detected_count": det, "low_count": low, "unknown_count": unknown, "files": list,
				"note": "detected_count : 3 détections ou plus (suspect). low_count : 1 ou 2 détections, souvent des faux positifs (archives auto-extractibles, outils, logiciels peu connus). « Unknown » : fichier jamais vu par VirusTotal."}), nil
		}})

	register(&Tool{Name: "get_tcp_connections", Label: "TCPView : connexions par programme", Kind: Read, Timeout: 2 * time.Minute,
		Description: "Sysinternals Tcpvcon (TCPView en ligne de commande) : toutes les connexions TCP/UDP avec le programme responsable, regroupées par programme. Plus fiable que get_network_connections pour les services partagés. Utile pour repérer un programme qui communique avec Internet à l'insu de l'utilisateur.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := sysRunB(ctx, "tcpvcon", 2*time.Minute, false, "-a", "-c", "-n")
			if r, ok := noSuite(out, err); ok {
				return r, nil
			}
			conns := sysinternals.ParseTcpvcon(out)
			if len(conns) == 0 && err != nil {
				return result(false, ps.Tail(out, 5), err), nil
			}
			type agg struct {
				Process     string   `json:"process"`
				Established int      `json:"established"`
				Listening   int      `json:"listening"`
				Remotes     []string `json:"remotes,omitempty"`
			}
			by := map[string]*agg{}
			for _, c := range conns {
				a := by[c.Process]
				if a == nil {
					a = &agg{Process: c.Process}
					by[c.Process] = a
				}
				switch strings.ToUpper(c.State) {
				case "ESTABLISHED":
					a.Established++
					if len(a.Remotes) < 8 {
						a.Remotes = append(a.Remotes, c.Remote)
					}
				case "LISTENING", "LISTEN":
					a.Listening++
				}
			}
			var list []*agg
			for _, a := range by {
				list = append(list, a)
			}
			sort.Slice(list, func(i, j int) bool { return list[i].Established > list[j].Established })
			return jsonOf(map[string]any{"total": len(conns), "by_process": list}), nil
		}})

	register(&Tool{Name: "get_unsigned_dlls", Label: "ListDLLs : DLL non signées", Kind: Read, Timeout: 6 * time.Minute,
		Description: "Sysinternals ListDLLs : DLL non signées chargées dans les processus en cours. Une DLL non signée chargée depuis AppData ou Temp dans un processus système ou l'Explorateur évoque une injection (logiciel malveillant, publicitaire, ou vieux module d'un logiciel légitime).",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := sysRunB(ctx, "Listdlls", 6*time.Minute, false, "-u")
			if r, ok := noSuite(out, err); ok {
				return r, nil
			}
			dlls := sysinternals.ParseListDlls(out)
			type agg struct {
				Path      string   `json:"path"`
				Risky     bool     `json:"risky"`
				Processes []string `json:"processes"`
			}
			by := map[string]*agg{}
			var order []string
			for _, d := range dlls {
				k := strings.ToLower(d.Path)
				// Images natives .NET (NGEN) : jamais signées, normales.
				if strings.Contains(k, `\assembly\nativeimages_`) {
					continue
				}
				a := by[k]
				if a == nil {
					a = &agg{Path: d.Path, Risky: reRiskyLoc.MatchString(d.Path)}
					by[k] = a
					order = append(order, k)
				}
				if len(a.Processes) < 10 {
					a.Processes = append(a.Processes, fmt.Sprintf("%s (%d)", d.Process, d.PID))
				}
			}
			list := []*agg{}
			risky := 0
			for _, k := range order {
				list = append(list, by[k])
				if by[k].Risky {
					risky++
				}
			}
			sort.SliceStable(list, func(i, j int) bool { return list[i].Risky && !list[j].Risky })
			return jsonOf(map[string]any{"unsigned_count": len(list), "risky_count": risky, "dlls": list,
				"note": "risky : chargée depuis AppData, Temp ou Public. Vérifier avec virustotal_check."}), nil
		}})

	register(&Tool{Name: "get_cpu_features", Label: "Coreinfo : virtualisation du processeur", Kind: Read, Timeout: time.Minute,
		Description: "Sysinternals Coreinfo : le processeur prend-il en charge la virtualisation (VT-x/AMD-V, SLAT) ? Utile quand WSL, Hyper-V, un émulateur Android ou la sécurité basée sur la virtualisation ne fonctionnent pas (souvent : virtualisation désactivée dans le BIOS).",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := sysRunB(ctx, "Coreinfo", time.Minute, false, "-v")
			if r, ok := noSuite(out, err); ok {
				return r, nil
			}
			cpu, feats := sysinternals.ParseCoreinfo(out)
			if len(feats) == 0 {
				return result(false, ps.Tail(out, 8), errors.New("sortie de Coreinfo non reconnue")), nil
			}
			has := map[string]bool{}
			for _, f := range feats {
				has[f.Name] = f.Present
			}
			virt := has["VMX"] || has["SVM"]
			note := "Virtualisation matérielle disponible."
			switch {
			case has["HYPERVISOR"]:
				note = "Un hyperviseur est déjà actif (Hyper-V, WSL 2 ou sécurité basée sur la virtualisation) : la virtualisation est donc activée ; Coreinfo ne voit plus VMX/SVM dans ce cas."
			case !virt:
				note = "Virtualisation non détectée : l'activer dans le BIOS/UEFI (Intel VT-x ou AMD SVM), si le processeur la prend en charge."
			}
			return jsonOf(map[string]any{"cpu": cpu, "virtualization": virt || has["HYPERVISOR"], "hypervisor_present": has["HYPERVISOR"], "features": feats, "note": note}), nil
		}})

	register(&Tool{Name: "find_alternate_streams", Label: "Streams : flux cachés", Kind: Read, Timeout: 10 * time.Minute,
		Description: "Sysinternals Streams : fichiers portant des flux de données alternatifs NTFS (ADS), une cachette classique de logiciels malveillants. Le flux « Zone.Identifier » (fichier téléchargé d'Internet) est normal et compté à part. Défaut : profil de l'utilisateur.",
		Schema:      obj(map[string]any{"path": str("Dossier à analyser (sous-dossiers inclus)")}),
		native: func(ctx context.Context, in map[string]any) (string, error) {
			p := getString(in, "path")
			if p == "" {
				p = os.Getenv("USERPROFILE")
			}
			out, err := sysRun(ctx, "streams", 10*time.Minute, "-s", p)
			if r, ok := noSuite(out, err); ok {
				return r, nil
			}
			all := sysinternals.ParseStreams(out)
			zone := 0
			other := []sysinternals.Stream{}
			for _, s := range all {
				if strings.EqualFold(s.Stream, "Zone.Identifier") || strings.EqualFold(s.Stream, "SmartScreen") {
					zone++
					continue
				}
				other = append(other, s)
			}
			sort.Slice(other, func(i, j int) bool { return other[i].Size > other[j].Size })
			if len(other) > 100 {
				other = other[:100]
			}
			return jsonOf(map[string]any{"path": p, "downloaded_marks": zone, "unusual_count": len(other), "unusual": other,
				"note": "Un flux de plusieurs Ko ou Mo sur un fichier ordinaire est suspect. Certains logiciels (Dropbox, antivirus, navigateurs) en créent de petits légitimement."}), nil
		}})

	register(&Tool{Name: "get_pending_file_moves", Label: "PendMoves : opérations au redémarrage", Kind: Read, Timeout: time.Minute,
		Description: "Sysinternals PendMoves : fichiers que Windows remplacera ou supprimera au prochain redémarrage (mises à jour, désinstallations, nettoyage antivirus). Explique un « redémarrage en attente » ou une mise à jour bloquée.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := sysRunB(ctx, "pendmoves", time.Minute, false)
			if r, ok := noSuite(out, err); ok {
				return r, nil
			}
			list := sysinternals.ParsePendMoves(out)
			del := 0
			for _, m := range list {
				if strings.EqualFold(m.Target, "DELETE") {
					del++
				}
			}
			sample := list
			if len(sample) > 50 {
				sample = sample[:50]
			}
			return jsonOf(map[string]any{"count": len(list), "deletions": del, "replacements": len(list) - del, "moves": sample}), nil
		}})

	register(&Tool{Name: "tcp_ping", Label: "PsPing : latence TCP", Kind: Read, Timeout: 2 * time.Minute,
		Description: "Sysinternals PsPing : mesure la latence et les pertes en ouvrant des connexions TCP (port 443 par défaut). Fonctionne même quand le ping classique (ICMP) est bloqué par le réseau ou un pare-feu. Cible au format hôte:port.",
		Schema:      obj(map[string]any{"target": str("Hôte:port (défaut 1.1.1.1:443)"), "count": integer("Nombre de mesures (défaut 10, max 50)")}),
		native: func(ctx context.Context, in map[string]any) (string, error) {
			t := getString(in, "target")
			if t == "" {
				t = "1.1.1.1:443"
			}
			if !strings.Contains(t, ":") {
				t += ":443"
			}
			if !reHostPort.MatchString(t) {
				return result(false, "", errors.New("cible invalide (attendu hôte:port)")), nil
			}
			n, ok := getInt(in, "count")
			if !ok || n < 1 {
				n = 10
			}
			if n > 50 {
				n = 50
			}
			out, err := sysRun(ctx, "psping", 2*time.Minute, "-n", strconv.Itoa(n), t)
			if r, ok := noSuite(out, err); ok {
				return r, nil
			}
			s, ok := sysinternals.ParsePsping(out)
			if !ok {
				return result(false, ps.Tail(out, 6), errors.New("aucune connexion n'a abouti")), nil
			}
			return jsonOf(map[string]any{"target": t, "stats": s}), nil
		}})

	register(&Tool{Name: "capture_process_dump", Label: "ProcDump : capturer un programme figé", Kind: Action, Timeout: 20 * time.Minute, NoRestore: true,
		Description: "Sysinternals ProcDump : enregistre l'état complet d'un programme figé ou anormalement lent (vidage mémoire, sans l'arrêter ; taille ≈ mémoire utilisée par le programme) sur la clé, puis l'analyse avec le débogueur Microsoft s'il est présent (module en cause, exception). Le vidage peut contenir des données personnelles ouvertes dans le programme : il reste sur la clé.",
		Schema:      obj(map[string]any{"pid": integer("PID du programme"), "name": str("Nom du processus (vérification)")}, "pid", "name"),
		validate: func(in map[string]any) error {
			pid, ok := getInt(in, "pid")
			if !ok || pid <= 4 {
				return fmt.Errorf("pid invalide")
			}
			if getString(in, "name") == "" {
				return fmt.Errorf("nom manquant")
			}
			return nil
		},
		native: func(ctx context.Context, in map[string]any) (string, error) {
			pid, _ := getInt(in, "pid")
			name := NormalizeProcName(getString(in, "name"))
			if p, err := os.FindProcess(pid); err != nil || p == nil {
				return result(false, "", fmt.Errorf("aucun processus avec le PID %d", pid)), nil
			}
			dir := filepath.Join(usbReportDir(), "dumps")
			_ = os.MkdirAll(dir, 0o755)
			file := filepath.Join(dir, fmt.Sprintf("%s_%d_%s.dmp", name, pid, time.Now().Format("20060102-150405")))
			// Vidage complet (-ma) : seul format fiable pour analyser un programme
			// figé, en particulier .NET ; taille ≈ mémoire utilisée par le programme.
			out, err := sysRunB(ctx, "procdump", 10*time.Minute, false, "-ma", strconv.Itoa(pid), file)
			if r, ok := noSuite(out, err); ok {
				return r, nil
			}
			st, serr := os.Stat(file)
			if serr != nil {
				return result(false, ps.Tail(out, 6), errors.New("vidage non créé")), nil
			}
			if st.Size() < 64<<10 {
				return result(false, ps.Tail(out, 8), fmt.Errorf("vidage incomplet (%d octets)", st.Size())), nil
			}
			res := map[string]any{"ok": true, "dump": file, "size_mb": float64(st.Size()*10>>20) / 10, "procdump": ps.Tail(out, 4)}
			if cdb := crashdump.FindCDB(usbBase()); cdb != "" {
				res["analysis"] = crashdump.Analyze(ctx, cdb, file, filepath.Join(usbBase(), "tools", "symbols"), 8*time.Minute)
			} else {
				res["analysis_note"] = "Débogueur absent (tools\\debuggers) : vidage enregistré sans analyse."
			}
			return jsonOf(res), nil
		}})
}

var reHostPort = regexp.MustCompile(`^[A-Za-z0-9.\-]+:\d{1,5}$|^\[[0-9A-Fa-f:]+\]:\d{1,5}$`)

func vtPos(v *sysinternals.VT) int {
	if v == nil {
		return 0
	}
	return v.Positives
}

func vtStatus(v *sysinternals.VT) string {
	if v == nil {
		return ""
	}
	return v.Status
}
