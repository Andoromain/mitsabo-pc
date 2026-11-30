package tools

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/ps"
	"github.com/Andoromain/mitsabo-pc/internal/sysinternals"
)

var errNoSuite = errors.New("suite Sysinternals absente de la clé : lancer d'abord « sysinternals_install »")

func sysRun(ctx context.Context, tool string, timeout time.Duration, args ...string) (string, error) {
	exe := sysinternals.Exe(usbBase(), tool)
	if exe == "" {
		return "", errNoSuite
	}
	return ps.RunNative(ctx, timeout, exe, append([]string{"-accepteula", "-nobanner"}, args...)...)
}

func init() {
	register(&Tool{Name: "get_sysinternals_status", Label: "Sysinternals : état", Kind: Read,
		Description: "Indique si la suite Microsoft Sysinternals est installée sur la clé (dossier, nombre d'outils, date).",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			return jsonOf(sysinternals.GetStatus(usbBase())), nil
		}})
	register(&Tool{Name: "sysinternals_install", Label: "Installer Sysinternals sur la clé", Kind: Action, Timeout: 15 * time.Minute, NoRestore: true,
		Description: "Télécharge les outils Microsoft Sysinternals depuis le site officiel (download.sysinternals.com) et les installe sur la clé dans tools\\sysinternals. Par défaut les outils essentiels (Autoruns, Sigcheck, Handle, Process Explorer, Process Monitor, TCPView, RAMMap, DiskMon, ZoomIt) ; complete=true pour toute la suite (environ 360 Mo). Ne modifie pas le PC. Sert aussi à les mettre à jour.",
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
		Description: "Analyse Sysinternals Autoruns (autorunsc) : tous les points de démarrage automatique (Run, services, pilotes, tâches planifiées, extensions de l'Explorateur, navigateurs, WMI…) avec vérification des signatures. Par défaut, les éléments Microsoft sont masqués. Signale les éléments non signés, orphelins ou lancés depuis un dossier temporaire. 1 à 5 minutes.",
		Schema:      obj(map[string]any{"include_microsoft": map[string]any{"type": "boolean", "description": "Inclure les éléments Microsoft (défaut : non)"}}),
		native: func(ctx context.Context, in map[string]any) (string, error) {
			args := []string{"-a", "*", "-c", "-s"}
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
