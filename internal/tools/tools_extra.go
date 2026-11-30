package tools

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/bench"
	"github.com/Andoromain/mitsabo-pc/internal/crashdump"
	"github.com/Andoromain/mitsabo-pc/internal/foldersize"
	"github.com/Andoromain/mitsabo-pc/internal/ps"
	"github.com/Andoromain/mitsabo-pc/internal/smart"
)

var reProductKey = regexp.MustCompile(`^[A-Z0-9]{5}(-[A-Z0-9]{5}){4}$`)

// smartDisk : un disque avec sa note SMART.
type smartDisk struct {
	Number        int     `json:"number"`
	Model         string  `json:"model"`
	Serial        string  `json:"serial"`
	Firmware      string  `json:"firmware"`
	Interface     string  `json:"interface"`
	Bus           string  `json:"bus"`
	Media         string  `json:"media"`
	SizeGB        float64 `json:"size_gb"`
	WindowsHealth string  `json:"windows_health"`
	*smart.Report
}

func smartDetails(ctx context.Context, in map[string]any) (string, error) {
	body, err := scripts.ReadFile("scripts/smart_inventory.ps1")
	if err != nil {
		return "", err
	}
	out, err := ps.RunScript(ctx, string(body), nil, 2*time.Minute)
	if err != nil {
		return "", err
	}
	var inv struct {
		Error string `json:"error"`
		Disks []struct {
			Number         int      `json:"number"`
			Model          string   `json:"model"`
			Serial         string   `json:"serial"`
			Firmware       string   `json:"firmware"`
			Interface      string   `json:"interface"`
			Bus            string   `json:"bus"`
			Media          string   `json:"media"`
			SizeGB         float64  `json:"size_gb"`
			WindowsHealth  string   `json:"windows_health"`
			ATAData        string   `json:"ata_data"`
			ATAThresholds  string   `json:"ata_thresholds"`
			RelTemperature *int     `json:"rel_temperature"`
			RelWear        *int     `json:"rel_wear"`
			RelHours       *uint64  `json:"rel_hours"`
			RelReadErrors  *float64 `json:"rel_read_errors"`
		} `json:"disks"`
	}
	if err := json.Unmarshal([]byte(out), &inv); err != nil {
		return out, nil
	}
	if inv.Error != "" {
		return out, nil
	}
	var disks []smartDisk
	for _, d := range inv.Disks {
		sd := smartDisk{Number: d.Number, Model: d.Model, Serial: d.Serial, Firmware: d.Firmware, Interface: d.Interface,
			Bus: d.Bus, Media: d.Media, SizeGB: d.SizeGB, WindowsHealth: d.WindowsHealth}
		var rep smart.Report
		switch {
		case d.ATAData != "":
			data, _ := base64.StdEncoding.DecodeString(d.ATAData)
			th, _ := base64.StdEncoding.DecodeString(d.ATAThresholds)
			rep = smart.ParseATA(data, th)
		case strings.EqualFold(d.Bus, "NVMe"):
			if log, err := smart.ReadNVMe(d.Number); err == nil {
				rep = smart.ParseNVMe(log)
			} else {
				rep = smart.Report{Health: "Inconnu", Source: "Windows", Reasons: []string{"journal NVMe illisible : " + err.Error()}}
			}
		default:
			rep = smart.Report{Health: "Inconnu", Source: "Windows", Reasons: []string{"SMART non accessible (disque virtuel, boîtier USB ou contrôleur RAID)"}}
		}
		if rep.Source == "Windows" {
			if d.RelTemperature != nil && *d.RelTemperature > 0 {
				rep.TemperatureC = d.RelTemperature
			}
			rep.PowerOnHours = d.RelHours
			if d.RelWear != nil && *d.RelWear > 0 {
				l := 100 - *d.RelWear
				rep.LifeRemaining = &l
			}
			switch strings.ToLower(d.WindowsHealth) {
			case "unhealthy":
				rep.Health = "Mauvais"
			case "warning":
				rep.Health = "Prudence"
			}
		}
		if rep.TemperatureC != nil && *rep.TemperatureC >= 60 && rep.Health == "Bon" {
			rep.Health = "Prudence"
			rep.Reasons = append(rep.Reasons, fmt.Sprintf("température élevée : %d °C", *rep.TemperatureC))
		}
		r := rep
		sd.Report = &r
		disks = append(disks, sd)
	}
	b, _ := json.Marshal(map[string]any{"disks": disks, "rules": "Note inspirée de CrystalDiskInfo : Mauvais si un attribut passe sous son seuil ou alerte critique NVMe ; Prudence si secteurs réalloués, en attente ou non corrigibles, vie restante ≤ 10 % ou erreurs NVMe."})
	return string(b), nil
}

// usbBase renvoie le dossier de Mitsabo PC (la clé USB).
func usbBase() string {
	if h := os.Getenv("MITSABO_HOME"); h != "" {
		return h
	}
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

// usbReportDir renvoie le dossier des rapports de ce PC sur la clé.
func usbReportDir() string {
	base := usbBase()
	host, _ := os.Hostname()
	d := filepath.Join(base, "rapports", host)
	_ = os.MkdirAll(d, 0o755)
	return d
}

func init() {
	// ---------------- LECTURE ----------------
	register(&Tool{Name: "get_smart_details", Label: "Santé SMART des disques", Kind: Read, Timeout: 3 * time.Minute, native: smartDetails,
		Description: "Santé détaillée de chaque disque façon CrystalDiskInfo : note Bon/Prudence/Mauvais avec raisons, attributs SMART ATA (secteurs réalloués, en attente, non corrigibles, CRC…), journal de santé NVMe (usure, réserve, erreurs, données écrites), température, heures de fonctionnement, vie restante."})
	register(&Tool{Name: "get_memory_info", Label: "Mémoire (barrettes)", Kind: Read, script: "memory_info.ps1",
		Description: "Barrettes de RAM (emplacement, capacité, type DDR, fréquence, fabricant, référence), emplacements libres, capacité maximale, mémoire virtuelle, fichier d'échange et résultats des derniers tests mémoire Windows."})
	register(&Tool{Name: "get_temperatures", Label: "Températures", Kind: Read, script: "temperatures.ps1",
		Description: "Températures disponibles : zones thermiques ACPI (approximation du CPU), disques, cartes NVIDIA (nvidia-smi). La température exacte du CPU n'est pas toujours exposée par Windows."})
	register(&Tool{Name: "get_battery", Label: "Batterie", Kind: Read, script: "battery.ps1",
		Description: "Batterie des portables : charge, capacité d'origine, capacité réelle, santé en %, nombre de cycles, autonomie estimée."})
	register(&Tool{Name: "battery_report", Label: "Rapport batterie Windows", Kind: Read, Timeout: 2 * time.Minute,
		Description: "Génère le rapport détaillé de Windows (powercfg /batteryreport) dans le dossier des rapports de la clé et renvoie son chemin.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			p := filepath.Join(usbReportDir(), "batterie_"+time.Now().Format("2006-01-02_15-04-05")+".html")
			out, err := ps.RunNative(ctx, time.Minute, "powercfg.exe", "/batteryreport", "/output", p)
			_, statErr := os.Stat(p)
			return result(statErr == nil, ps.Tail(out, 3)+"\n"+p, err), nil
		}})
	register(&Tool{Name: "get_drivers", Label: "Pilotes", Kind: Read, script: "drivers.ps1", Timeout: 2 * time.Minute,
		Description: "Périphériques en erreur dans le Gestionnaire de périphériques (code et signification) et pilotes tiers de plus de 5 ans."})
	register(&Tool{Name: "get_license_status", Label: "Licence Windows", Kind: Read, script: "license_status.ps1", Timeout: 2 * time.Minute,
		Description: "Lecture seule : état d'activation de Windows (et Office), canal de licence (OEM, Retail, Volume), fin de période de grâce, présence d'une clé OEM dans le BIOS."})
	register(&Tool{Name: "get_bsod_analysis", Label: "Écrans bleus", Kind: Read, script: "bsod_analysis.ps1",
		Description: "Écrans bleus des 90 derniers jours : codes d'arrêt (BugCheck) avec leur signification et cause probable, fichiers minidump présents."})
	register(&Tool{Name: "get_crash_dumps", Label: "Analyse des minidumps", Kind: Read, Timeout: 20 * time.Minute, native: crashDumps,
		Description: "Analyse les fichiers de vidage des écrans bleus (C:\\Windows\\Minidump, MEMORY.DMP) façon BlueScreenView : code d'arrêt, explication, pilote probablement en cause (adresse fautive ou pile d'appels), pilotes présents dans la pile. Si le débogueur Microsoft cdb.exe est présent (clé tools\\debuggers ou Windows Kits), ajoute l'analyse « !analyze -v » (module et version exacts, symboles téléchargés depuis Microsoft).",
		Schema: obj(map[string]any{
			"deep": map[string]any{"type": "boolean", "description": "Analyse approfondie avec cdb.exe si disponible (défaut : oui, 3 vidages les plus récents)"},
			"max":  integer("Nombre maximal de vidages lus (défaut 10)"),
			"path": str("Dossier ou fichier .dmp à analyser à la place de C:\\Windows\\Minidump"),
		})})
	register(&Tool{Name: "get_security_audit", Label: "Audit de sécurité", Kind: Read, script: "security_audit.ps1", Timeout: 2 * time.Minute,
		Description: "Indices de logiciels indésirables : tâches planifiées tierces suspectes (scripts encodés, AppData, mshta…), entrées du fichier hosts, extensions de Chrome, Edge et Firefox."})
	register(&Tool{Name: "get_pending_updates", Label: "Mises à jour en attente", Kind: Read, script: "pending_updates.ps1", Timeout: 6 * time.Minute,
		Description: "Liste les mises à jour Windows disponibles mais non installées (titre, KB, taille, gravité). Recherche lente : 1 à 5 minutes."})
	register(&Tool{Name: "get_folder_sizes", Label: "Plus gros dossiers", Kind: Read, Timeout: 3 * time.Minute,
		Description: "Taille des dossiers d'un lecteur ou d'un dossier (premier niveau et 25 plus gros sous-dossiers). Analyse limitée à 2 minutes.",
		Schema:      obj(map[string]any{"path": str("Dossier à analyser (défaut : lecteur système, ex. C:\\)")}),
		native: func(ctx context.Context, in map[string]any) (string, error) {
			p := getString(in, "path")
			if p == "" {
				p = os.Getenv("SystemDrive") + `\`
				if p == `\` {
					p = "/"
				}
			}
			r, err := foldersize.Scan(ctx, p, 2*time.Minute)
			if err != nil {
				return result(false, "", err), nil
			}
			b, _ := json.Marshal(r)
			return string(b), nil
		}})

	// ---------------- ACTIONS ----------------
	register(&Tool{Name: "disk_benchmark", NoRestore: true, Label: "Test de vitesse du disque", Kind: Action, Timeout: 10 * time.Minute,
		Description: "Mesure la vitesse réelle d'un lecteur (lecture/écriture séquentielles 1 Mo et aléatoires 4 Ko, sans cache) avec un fichier temporaire supprimé à la fin. À éviter sur un disque en mauvaise santé.",
		Schema: obj(map[string]any{
			"drive":   str("Lecteur, ex. C: (défaut : lecteur système)"),
			"size_mb": map[string]any{"type": "integer", "enum": []int{256, 512, 1024}, "description": "Taille du fichier de test"},
		}),
		validate: func(in map[string]any) error {
			d := strings.ToUpper(getString(in, "drive"))
			if d != "" && !reDrive.MatchString(d) {
				return fmt.Errorf("lecteur invalide")
			}
			in["drive"] = d
			return nil
		},
		native: func(ctx context.Context, in map[string]any) (string, error) {
			d := getString(in, "drive")
			dir := os.TempDir()
			if d != "" && !strings.EqualFold(d, os.Getenv("SystemDrive")) {
				dir = d + `\`
			}
			size, ok := getInt(in, "size_mb")
			if !ok {
				size = 512
			}
			r, err := bench.Run(ctx, dir, size)
			if err != nil {
				return result(false, "", err), nil
			}
			b, _ := json.Marshal(r)
			return string(b), nil
		}})
	register(&Tool{Name: "schedule_memory_test", Label: "Programmer le test de la RAM", Kind: Action,
		Description: "Programme l'outil de diagnostic de la mémoire Windows au prochain redémarrage (bcdedit /bootsequence {memdiag}). Le test dure 10 à 30 min ; le résultat apparaît ensuite dans get_memory_info.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			out, err := ps.RunNative(ctx, 30*time.Second, "bcdedit.exe", "/bootsequence", "{memdiag}")
			return result(err == nil, ps.Tail(out, 3)+"\nLe test se lancera au prochain redémarrage.", err), nil
		}})
	register(&Tool{Name: "enable_minidumps", Label: "Activer les vidages mémoire", Kind: Action, script: "enable_minidumps.ps1",
		Description: "Si l'enregistrement des vidages mémoire est désactivé, le règle sur « Automatique » pour que le prochain écran bleu laisse un fichier analysable. Ne change rien s'il est déjà actif."})
	register(&Tool{Name: "defender_update", Label: "Mettre à jour Defender", Kind: Action, script: "defender_update.ps1", Timeout: 10 * time.Minute,
		Description: "Met à jour les signatures de Microsoft Defender."})
	register(&Tool{Name: "defender_scan", Label: "Analyse antivirus Defender", Kind: Action, script: "defender_scan.ps1", Timeout: 4 * time.Hour,
		Description: "Lance une analyse Microsoft Defender (quick : 5 à 15 min, full : 1 à 3 h) et liste les menaces détectées.",
		Schema:      obj(map[string]any{"type": map[string]any{"type": "string", "enum": []string{"quick", "full"}}}),
		validate: func(in map[string]any) error {
			if t := getString(in, "type"); t != "" && t != "quick" && t != "full" {
				return fmt.Errorf("type : quick ou full")
			}
			return nil
		}})
	register(&Tool{Name: "install_updates", Label: "Installer les mises à jour", Kind: Action, script: "install_updates.ps1", Timeout: 3 * time.Hour,
		Description: "Télécharge et installe les mises à jour Windows en attente (sans accepter de contrat à la place de l'utilisateur). Peut durer longtemps et demander un redémarrage."})
	register(&Tool{Name: "activate_windows", Label: "Activer Windows (clé officielle)", Kind: Action, script: "activate_windows.ps1", Timeout: 3 * time.Minute,
		Description: "Activation officielle en ligne de Windows avec une clé de produit valide du client, ou à défaut la clé OEM inscrite dans le BIOS du PC (slmgr /ipk puis /ato). Internet requis.",
		Schema:      obj(map[string]any{"key": str("Clé de produit XXXXX-XXXXX-XXXXX-XXXXX-XXXXX (vide : clé OEM du BIOS)")}),
		validate: func(in map[string]any) error {
			k := strings.ToUpper(getString(in, "key"))
			if k != "" && !reProductKey.MatchString(k) {
				return fmt.Errorf("format de clé invalide (XXXXX-XXXXX-XXXXX-XXXXX-XXXXX)")
			}
			in["key"] = k
			return nil
		}})

	DiagnosticSet = append(DiagnosticSet,
		"get_smart_details", "get_memory_info", "get_temperatures", "get_battery",
		"get_drivers", "get_license_status", "get_bsod_analysis", "get_security_audit")
	// L'analyse des minidumps (sans cdb, rapide) fait partie du diagnostic.
	DiagnosticSet = append(DiagnosticSet, "get_crash_dumps_quick")
	register(&Tool{Name: "get_crash_dumps_quick", Label: "Minidumps (lecture rapide)", Kind: Read, Timeout: 2 * time.Minute,
		Description: "Comme get_crash_dumps mais sans le débogueur : code d'arrêt et pilote probable des 10 derniers vidages.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			return crashDumps(ctx, map[string]any{"deep": false, "max": float64(10)})
		}})
}

func crashDumps(ctx context.Context, in map[string]any) (string, error) {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	var files []string
	if p := getString(in, "path"); p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			files = []string{p}
		} else {
			files, _ = filepath.Glob(filepath.Join(p, "*.dmp"))
		}
	} else {
		files, _ = filepath.Glob(filepath.Join(root, "Minidump", "*.dmp"))
		if _, err := os.Stat(filepath.Join(root, "MEMORY.DMP")); err == nil {
			files = append(files, filepath.Join(root, "MEMORY.DMP"))
		}
	}
	// Plus récents d'abord.
	type fi struct {
		path string
		mod  time.Time
	}
	var list []fi
	for _, f := range files {
		if st, err := os.Stat(f); err == nil {
			list = append(list, fi{f, st.ModTime()})
		}
	}
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j].mod.After(list[j-1].mod); j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
	max, ok := getInt(in, "max")
	if !ok || max <= 0 {
		max = 10
	}
	if len(list) > max {
		list = list[:max]
	}
	deep := true
	if v, ok := in["deep"].(bool); ok {
		deep = v
	}
	cdb := crashdump.FindCDB(usbBase())
	type entry struct {
		*crashdump.Dump
		Error string          `json:"error,omitempty"`
		Deep  *crashdump.Deep `json:"deep,omitempty"`
	}
	var out []entry
	culprits := map[string]int{}
	for i, item := range list {
		f := item.path
		d, err := crashdump.ParseFile(f)
		e := entry{Dump: d}
		if err != nil {
			e = entry{Dump: &crashdump.Dump{File: f, Date: f2(item.mod)}, Error: err.Error()}
		}
		if deep && cdb != "" && i < 3 && ctx.Err() == nil {
			r := crashdump.Analyze(ctx, cdb, f, filepath.Join(usbBase(), "tools", "symbols"), 5*time.Minute)
			e.Deep = &r
		}
		name := ""
		if e.Deep != nil && e.Deep.Image != "" {
			name = e.Deep.Image
		} else if e.Dump != nil {
			name = e.Dump.Culprit
		}
		if name != "" {
			culprits[name]++
		}
		out = append(out, e)
	}
	b, _ := json.Marshal(map[string]any{
		"count":        len(out),
		"dumps":        out,
		"top_culprits": culprits,
		"cdb":          map[string]any{"available": cdb != "", "path": cdb},
		"note": "Pilote « probable » : déduit de l'adresse fautive ou de la pile d'appels, comme BlueScreenView. " +
			"Pour l'analyse exacte, placer cdb.exe (Debugging Tools for Windows, Windows SDK) dans tools\\debuggers\\x64 sur la clé ; " +
			"les symboles sont téléchargés depuis Microsoft (Internet requis) et gardés dans tools\\symbols.",
	})
	return string(b), nil
}

func f2(t time.Time) string { return t.Format("2006-01-02T15:04:05") }
