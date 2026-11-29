package report

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Level : gravité d'une alerte.
type Level int

const (
	Info Level = iota
	Warn
	Crit
)

func (l Level) String() string {
	return [...]string{"info", "attention", "critique"}[l]
}

// Alert est un constat automatique du diagnostic hors IA.
type Alert struct {
	Level  Level  `json:"level"`
	Area   string `json:"area"`
	Text   string `json:"text"`
	Advice string `json:"advice,omitempty"`
}

// Metrics : quelques valeurs clés gardées dans l'historique pour comparer.
type Metrics struct {
	RAMUsedPct     *float64 `json:"ram_used_pct,omitempty"`
	SysFreeGB      *float64 `json:"system_free_gb,omitempty"`
	StartupEnabled *float64 `json:"startup_enabled,omitempty"`
	BootTimeS      *float64 `json:"boot_time_s,omitempty"`
	Errors         *float64 `json:"errors_7d,omitempty"`
	CleanableMB    *float64 `json:"cleanable_mb,omitempty"`
}

func decodeMap(s string) map[string]any {
	var m map[string]any
	_ = json.Unmarshal([]byte(s), &m)
	return m
}

func num(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	}
	return 0, false
}

func path(m map[string]any, keys ...string) any {
	var cur any = m
	for _, k := range keys {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = mm[k]
	}
	return cur
}

func list(v any) []map[string]any {
	arr, _ := v.([]any)
	var out []map[string]any
	for _, x := range arr {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func ptr(f float64) *float64 { return &f }

// Analyze applique des règles simples aux résultats des outils de lecture.
// latest : nom d'outil -> JSON brut.
func Analyze(latest map[string]string) ([]Alert, Metrics) {
	var a []Alert
	var met Metrics
	add := func(l Level, area, text, advice string) {
		a = append(a, Alert{Level: l, Area: area, Text: text, Advice: advice})
	}

	if s := decodeMap(latest["get_system_info"]); s != nil {
		if v, ok := num(s["ram_used_pct"]); ok {
			met.RAMUsedPct = ptr(v)
			if v >= 85 {
				add(Warn, "Mémoire", fmt.Sprintf("RAM utilisée à %.0f %%.", v), "Fermer les programmes gourmands ; si c'est permanent, ajouter de la RAM.")
			}
		}
		if v, ok := num(s["ram_total_gb"]); ok && v < 7.5 {
			add(Warn, "Mémoire", fmt.Sprintf("Seulement %.1f Go de RAM.", v), "8 Go minimum conseillés pour Windows 10/11 avec un navigateur moderne.")
		}
		if v, ok := num(s["uptime_hours"]); ok && v > 168 {
			add(Info, "Système", fmt.Sprintf("Pas de redémarrage depuis %.0f jours.", v/24), "Redémarrer (et non « Arrêter », à cause du démarrage rapide).")
		}
		if adm, ok := s["is_admin"].(bool); ok && !adm {
			add(Warn, "Mitsabo PC", "Lancé sans droits administrateur : certains contrôles sont incomplets.", "Relancer avec START.bat.")
		}
	}

	if d := decodeMap(latest["get_disk_info"]); d != nil {
		for _, v := range list(d["volumes"]) {
			drive, _ := v["drive"].(string)
			free, _ := num(v["free_gb"])
			pct, _ := num(v["free_pct"])
			if strings.EqualFold(drive, "C:") {
				met.SysFreeGB = ptr(free)
			}
			if pct < 10 || (strings.EqualFold(drive, "C:") && free < 15) {
				lvl := Warn
				if pct < 5 {
					lvl = Crit
				}
				add(lvl, "Disque", fmt.Sprintf("%s : %.1f Go libres (%.0f %%).", drive, free, pct), "Nettoyer les fichiers temporaires et le cache Windows Update.")
			}
		}
		for _, p := range list(d["physical"]) {
			name, _ := p["name"].(string)
			if media, _ := p["media"].(string); strings.EqualFold(media, "HDD") {
				add(Warn, "Disque", "Disque mécanique (HDD) : "+name+".", "Le passage à un SSD est l'amélioration la plus efficace contre les lenteurs.")
			}
			if h, _ := p["health"].(string); h != "" && !strings.EqualFold(h, "Healthy") {
				add(Crit, "Disque", fmt.Sprintf("Santé du disque %s : %s.", name, h), "Sauvegarder les données immédiatement et prévoir le remplacement.")
			}
			if v, ok := num(p["read_errors"]); ok && v > 0 {
				add(Warn, "Disque", fmt.Sprintf("%s : %.0f erreurs de lecture.", name, v), "Surveiller ; sauvegarder les données.")
			}
			if v, ok := num(p["wear_pct"]); ok && v >= 80 {
				add(Warn, "Disque", fmt.Sprintf("%s : usure à %.0f %%.", name, v), "SSD en fin de vie : prévoir le remplacement.")
			}
			if v, ok := num(p["temperature_c"]); ok && v >= 55 {
				add(Warn, "Disque", fmt.Sprintf("%s : %.0f °C.", name, v), "Vérifier la ventilation.")
			}
		}
		for _, s := range list(d["smart_predict"]) {
			if f, _ := s["predict_failure"].(bool); f {
				add(Crit, "Disque", "SMART prédit une panne de disque.", "Sauvegarder immédiatement et remplacer le disque.")
			}
		}
	}

	if s := decodeMap(latest["get_startup_items"]); s != nil {
		if v, ok := num(s["enabled_count"]); ok {
			met.StartupEnabled = ptr(v)
			if v > 10 {
				add(Warn, "Démarrage", fmt.Sprintf("%.0f programmes au démarrage.", v), "Désactiver ceux qui ne sont pas nécessaires.")
			}
		}
	}

	if e := decodeMap(latest["get_event_errors"]); e != nil {
		if v, ok := num(e["total_errors"]); ok {
			met.Errors = ptr(v)
		}
		c, _ := e["critical_30d"].(map[string]any)
		get := func(k string) float64 { v, _ := num(c[k]); return v }
		if v := get("bsod_bugcheck_1001"); v > 0 {
			add(Crit, "Stabilité", fmt.Sprintf("%.0f écran(s) bleu(s) en 30 jours.", v), "Vérifier pilotes, RAM (mdsched) et disque.")
		}
		if v := get("unexpected_shutdown_kernel_power_41"); v > 2 {
			add(Warn, "Stabilité", fmt.Sprintf("%.0f arrêts brutaux en 30 jours.", v), "Alimentation, surchauffe ou plantages : à investiguer.")
		}
		if v := get("disk_bad_block_7") + get("disk_paging_error_51") + get("disk_io_retried_153"); v > 0 {
			add(Crit, "Disque", fmt.Sprintf("%.0f erreurs disque dans le journal (30 jours).", v), "Sauvegarder les données ; tester le disque.")
		}
		if v := get("ntfs_corruption_55"); v > 0 {
			add(Warn, "Disque", "Corruption du système de fichiers détectée (NTFS 55).", "Programmer un chkdsk.")
		}
	}

	if u := decodeMap(latest["get_updates_security"]); u != nil {
		if b, _ := u["reboot_pending"].(bool); b {
			add(Warn, "Mises à jour", "Un redémarrage est en attente.", "Redémarrer pour terminer les mises à jour.")
		}
		if v, ok := num(u["days_since_update"]); ok && v > 45 {
			add(Warn, "Mises à jour", fmt.Sprintf("Dernière mise à jour il y a %.0f jours.", v), "Lancer Windows Update.")
		}
		def, _ := u["defender"].(map[string]any)
		av, _ := u["antivirus_products"].([]any)
		if rt, ok := def["realtime_protection"].(bool); ok && !rt && len(av) <= 1 {
			add(Crit, "Sécurité", "Protection en temps réel de Defender désactivée.", "Vérifier qu'un autre antivirus est actif, sinon réactiver Defender.")
		}
		var third []string
		for _, x := range av {
			if n, _ := x.(string); n != "" && !strings.Contains(strings.ToLower(n), "defender") {
				third = append(third, n)
			}
		}
		if len(third) > 1 {
			add(Warn, "Sécurité", "Plusieurs antivirus installés : "+strings.Join(third, ", ")+".", "Deux antivirus actifs ralentissent fortement le PC : n'en garder qu'un.")
		}
	}

	if p := decodeMap(latest["get_power_plan"]); p != nil {
		laptop, _ := p["laptop"].(bool)
		for _, act := range list(p["active"]) {
			n, _ := act["name"].(string)
			g, _ := act["guid"].(string)
			if g == "a1841308-3541-4fab-bc81-f71556f20b4a" && !laptop {
				add(Info, "Alimentation", "Mode « "+n+" » actif sur un PC fixe.", "Passer en mode Équilibré ou Performances.")
			}
		}
	}

	if t := decodeMap(latest["get_top_processes"]); t != nil {
		for _, pr := range list(t["by_cpu"]) {
			if v, ok := num(pr["cpu_pct"]); ok && v >= 50 {
				n, _ := pr["name"].(string)
				add(Warn, "Processus", fmt.Sprintf("%s utilise %.0f %% du processeur.", n, v), "Identifier le programme avant de l'arrêter.")
			}
			break
		}
	}

	if b := decodeMap(latest["get_boot_performance"]); b != nil {
		if boots := list(b["recent_boots"]); len(boots) > 0 {
			if v, ok := num(boots[0]["boot_time_s"]); ok && v > 0 {
				met.BootTimeS = ptr(v)
				if v > 90 {
					add(Warn, "Démarrage", fmt.Sprintf("Dernier démarrage : %.0f s.", v), "Voir les causes listées dans « Performance du démarrage ».")
				}
			}
		}
	}

	if c := decodeMap(latest["get_cleanup_estimate"]); c != nil {
		var total float64
		for _, k := range []string{"user_temp_mb", "windows_temp_mb", "wu_cache_mb"} {
			v, _ := num(c[k])
			total += v
		}
		met.CleanableMB = ptr(total)
		if total > 2000 {
			add(Info, "Disque", fmt.Sprintf("%.1f Go de fichiers temporaires récupérables.", total/1024), "Lancer le nettoyage.")
		}
	}

	if f := decodeMap(latest["get_failed_services"]); f != nil {
		var names []string
		for _, s := range list(f["stopped_auto_services"]) {
			if v, ok := num(s["exit_code"]); ok && v != 0 && v != 1077 {
				d, _ := s["display"].(string)
				names = append(names, d)
			}
		}
		if len(names) > 0 {
			add(Info, "Services", fmt.Sprintf("%d service(s) automatique(s) en échec : %s.", len(names), strings.Join(names, ", ")), "")
		}
	}

	sort.SliceStable(a, func(i, j int) bool { return a[i].Level > a[j].Level })
	return a, met
}

// Score calcule un indice de santé de 0 à 100 à partir des constats.
func Score(alerts []Alert) int {
	s := 100
	for _, a := range alerts {
		switch a.Level {
		case Crit:
			s -= 20
		case Warn:
			s -= 7
		case Info:
			s -= 2
		}
	}
	if s < 0 {
		s = 0
	}
	return s
}
