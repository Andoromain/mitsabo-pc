package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"regexp"
	"strings"

	"github.com/Andoromain/mitsabo-pc/internal/session"
	"github.com/Andoromain/mitsabo-pc/internal/tools"
)

// Libellés français des clés JSON les plus courantes.
var keyLabels = map[string]string{
	"computer": "Nom du PC", "user": "Utilisateur", "os": "Système", "version": "Version", "build": "Build",
	"arch": "Architecture", "install_date": "Installé le", "manufacturer": "Fabricant", "model": "Modèle",
	"bios": "BIOS", "cpu": "Processeur", "cores": "Cœurs", "threads": "Threads", "cpu_load_pct": "Charge CPU %",
	"gpu": "Carte graphique", "ram_total_gb": "RAM totale (Go)", "ram_free_gb": "RAM libre (Go)",
	"ram_used_pct": "RAM utilisée %", "uptime_hours": "Allumé depuis (h)", "last_boot": "Dernier démarrage",
	"is_admin": "Droits admin", "name": "Nom", "pid": "PID", "cpu_pct": "CPU %", "ram_mb": "RAM (Mo)",
	"io_kbps": "E/S (Ko/s)", "path": "Chemin", "by_cpu": "Par CPU", "by_ram": "Par mémoire", "by_io": "Par E/S",
	"process_count": "Nombre de processus", "items": "Éléments", "command": "Commande", "location": "Emplacement",
	"enabled": "Activé", "enabled_count": "Activés", "logon_tasks": "Tâches à l'ouverture de session",
	"volumes": "Volumes", "physical": "Disques physiques", "drive": "Lecteur", "label": "Nom", "fs": "Format",
	"size_gb": "Taille (Go)", "free_gb": "Libre (Go)", "free_pct": "Libre %", "media": "Type", "bus": "Bus",
	"health": "Santé", "status": "État", "temperature_c": "Temp. °C", "wear_pct": "Usure %",
	"read_errors": "Erreurs lecture", "write_errors": "Erreurs écriture", "power_on_hours": "Heures",
	"smart_predict": "Prédiction SMART", "source": "Source", "id": "ID", "count": "Nombre", "last": "Dernière",
	"message": "Message", "top": "Erreurs les plus fréquentes", "total_errors": "Total erreurs",
	"period_days": "Période (jours)", "critical_30d": "Événements graves (30 jours)", "display": "Nom affiché",
	"state": "État", "exit_code": "Code sortie", "stopped_auto_services": "Services arrêtés",
	"recent_boots": "Derniers démarrages", "boot_time_s": "Durée totale (s)", "main_path_s": "Jusqu'au bureau (s)",
	"post_boot_s": "Après bureau (s)", "slow_boot_causes": "Causes de lenteur", "degradation_ms": "Retard (ms)",
	"occurrences": "Occurrences", "fast_startup": "Démarrage rapide", "adapters": "Cartes réseau",
	"ip_config": "Configuration IP", "ping": "Ping", "dns_resolve": "Résolution DNS", "proxy_enabled": "Proxy actif",
	"last_update_date": "Dernière mise à jour", "days_since_update": "Jours depuis", "recent_hotfixes": "Mises à jour récentes",
	"reboot_pending": "Redémarrage en attente", "defender": "Microsoft Defender", "antivirus_products": "Antivirus installés",
	"plans": "Modes disponibles", "active": "Mode actif", "laptop": "Portable", "user_temp_mb": "Temp utilisateur (Mo)",
	"windows_temp_mb": "Temp Windows (Mo)", "wu_cache_mb": "Cache Windows Update (Mo)", "recycle_bin_mb": "Corbeille (Mo)",
	"note": "Remarque", "date": "Date", "type": "Type", "file": "Fichier", "publisher": "Éditeur", "programs": "Programmes",
}

func label(k string) string {
	if l, ok := keyLabels[k]; ok {
		return l
	}
	return strings.ReplaceAll(k, "_", " ")
}

func scalar(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "—", true
	case string:
		if x == "" {
			return "—", true
		}
		return x, true
	case bool:
		if x {
			return "oui", true
		}
		return "non", true
	case json.Number:
		return x.String(), true
	case float64:
		return fmt.Sprint(x), true
	}
	if arr, ok := v.([]any); ok {
		parts := []string{}
		for _, e := range arr {
			s, ok := scalar(e)
			if !ok {
				return "", false
			}
			parts = append(parts, s)
		}
		if len(parts) == 0 {
			return "—", true
		}
		return strings.Join(parts, ", "), true
	}
	return "", false
}

// renderValue transforme n'importe quel JSON ordonné en HTML lisible.
func renderValue(v any, depth int) string {
	if s, ok := scalar(v); ok {
		return html.EscapeString(s)
	}
	var b strings.Builder
	switch x := v.(type) {
	case *OMap:
		// Paires simples dans un tableau clé/valeur, sous-structures ensuite.
		var simple, complex []string
		for _, k := range x.Keys {
			if _, ok := scalar(x.Vals[k]); ok {
				simple = append(simple, k)
			} else {
				complex = append(complex, k)
			}
		}
		if len(simple) > 0 {
			b.WriteString(`<table class="kv">`)
			for _, k := range simple {
				s, _ := scalar(x.Vals[k])
				fmt.Fprintf(&b, "<tr><th>%s</th><td>%s</td></tr>", html.EscapeString(label(k)), html.EscapeString(s))
			}
			b.WriteString("</table>")
		}
		for _, k := range complex {
			fmt.Fprintf(&b, "<h4>%s</h4>", html.EscapeString(label(k)))
			b.WriteString(renderValue(x.Vals[k], depth+1))
		}
	case []any:
		var cols []string
		seen := map[string]bool{}
		allObj := true
		for _, e := range x {
			m, ok := e.(*OMap)
			if !ok {
				allObj = false
				break
			}
			for _, k := range m.Keys {
				if !seen[k] {
					seen[k] = true
					cols = append(cols, k)
				}
			}
		}
		if !allObj {
			for _, e := range x {
				b.WriteString(renderValue(e, depth+1))
			}
			break
		}
		b.WriteString(`<div class="scroll"><table class="grid"><tr>`)
		for _, c := range cols {
			fmt.Fprintf(&b, "<th>%s</th>", html.EscapeString(label(c)))
		}
		b.WriteString("</tr>")
		for _, e := range x {
			m := e.(*OMap)
			b.WriteString("<tr>")
			for _, c := range cols {
				cell := renderValue(m.Vals[c], depth+1)
				fmt.Fprintf(&b, "<td>%s</td>", cell)
			}
			b.WriteString("</tr>")
		}
		b.WriteString("</table></div>")
	}
	return b.String()
}

// RenderJSON rend un résultat d'outil (JSON brut) en HTML.
func RenderJSON(raw string) template.HTML {
	v, err := ParseOrdered(raw)
	if err != nil {
		return template.HTML("<pre>" + html.EscapeString(raw) + "</pre>")
	}
	return template.HTML(renderValue(v, 0))
}

var (
	reBold = regexp.MustCompile(`\*\*(.+?)\*\*`)
	reNum  = regexp.MustCompile(`^\d+[.)]\s+`)
)

// markdownLite convertit le Markdown simple de la synthèse en HTML.
func markdownLite(md string) template.HTML {
	var b strings.Builder
	inList := false
	closeList := func() {
		if inList {
			b.WriteString("</ul>")
			inList = false
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		esc := reBold.ReplaceAllString(html.EscapeString(t), "<b>$1</b>")
		switch {
		case t == "":
			closeList()
		case strings.HasPrefix(t, "#"):
			closeList()
			b.WriteString("<h4>" + strings.TrimSpace(strings.TrimLeft(esc, "#")) + "</h4>")
		case strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "• "):
			if !inList {
				b.WriteString("<ul>")
				inList = true
			}
			item := t
			for _, pre := range []string{"- ", "* ", "• "} {
				item = strings.TrimPrefix(item, pre)
			}
			item = strings.TrimSpace(item)
			b.WriteString("<li>" + reBold.ReplaceAllString(html.EscapeString(item), "<b>$1</b>") + "</li>")
		default:
			closeList()
			if reNum.MatchString(t) {
				b.WriteString(`<p class="step">` + esc + "</p>")
			} else {
				b.WriteString("<p>" + esc + "</p>")
			}
		}
	}
	closeList()
	return template.HTML(b.String())
}

type section struct {
	Title string
	Body  template.HTML
}

type compareRow struct {
	Label, Before, After, Trend string
}

type actionRow struct {
	Time, Label, Status, Input, Output string
}

type pageData struct {
	Machine, Date, Mode, OS, Model string
	Alerts                         []Alert
	Compare                        []compareRow
	PrevDate                       string
	Summary                        template.HTML
	Actions                        []actionRow
	Sections                       []section
	DryRun                         bool
}

// RenderHTML produit le rapport complet.
func RenderHTML(s *session.Session, snap Snapshot, prev *Snapshot) (string, error) {
	d := pageData{Machine: s.Machine, Date: s.Start.Format("02/01/2006 15:04"), Mode: snap.Mode, Alerts: snap.Alerts, DryRun: s.DryRun}
	if si := decodeMap(s.Latest["get_system_info"]); si != nil {
		d.OS = fmt.Sprintf("%v (build %v)", si["os"], si["build"])
		d.Model = fmt.Sprintf("%v %v — %v", si["manufacturer"], si["model"], si["cpu"])
	}
	if snap.Summary != "" {
		d.Summary = markdownLite(snap.Summary)
	}
	if prev != nil {
		d.PrevDate = prev.Date.Format("02/01/2006")
		row := func(l string, a, b *float64, lowerIsBetter bool) {
			if a == nil || b == nil {
				return
			}
			trend := "="
			if *b != *a {
				better := (*b < *a) == lowerIsBetter
				if better {
					trend = "mieux"
				} else {
					trend = "moins bien"
				}
			}
			d.Compare = append(d.Compare, compareRow{l, fmt.Sprintf("%.1f", *a), fmt.Sprintf("%.1f", *b), trend})
		}
		row("RAM utilisée (%)", prev.Metrics.RAMUsedPct, snap.Metrics.RAMUsedPct, true)
		row("Espace libre C: (Go)", prev.Metrics.SysFreeGB, snap.Metrics.SysFreeGB, false)
		row("Programmes au démarrage", prev.Metrics.StartupEnabled, snap.Metrics.StartupEnabled, true)
		row("Durée du démarrage (s)", prev.Metrics.BootTimeS, snap.Metrics.BootTimeS, true)
		row("Erreurs du journal (7 j)", prev.Metrics.Errors, snap.Metrics.Errors, true)
	}
	for _, c := range s.Actions() {
		in, _ := json.Marshal(c.Input)
		out := c.Output
		if c.Error != "" {
			out = c.Error + " " + out
		}
		d.Actions = append(d.Actions, actionRow{c.Time.Format("15:04:05"), c.Label, c.Status, string(in), out})
	}
	done := map[string]bool{}
	addSection := func(name string) {
		raw, ok := s.Latest[name]
		if !ok || done[name] {
			return
		}
		done[name] = true
		title := name
		if t, ok := tools.Get(name); ok {
			title = t.Label
		}
		d.Sections = append(d.Sections, section{title, RenderJSON(raw)})
	}
	for _, n := range tools.DiagnosticSet {
		addSection(n)
	}
	for _, t := range tools.All() {
		addSection(t.Name)
	}
	var buf bytes.Buffer
	if err := pageTpl.Execute(&buf, d); err != nil {
		return "", err
	}
	return buf.String(), nil
}

var pageTpl = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="fr"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Rapport Mitsabo PC — {{.Machine}} — {{.Date}}</title>
<style>
:root{--bg:#f6f7f9;--card:#fff;--ink:#1d2330;--muted:#667085;--line:#e4e7ec;--crit:#c0362c;--warn:#b7791f;--info:#2f6fb3;--ok:#2f855a}
*{box-sizing:border-box}body{margin:0;font:14px/1.5 "Segoe UI",system-ui,sans-serif;background:var(--bg);color:var(--ink)}
header{background:#1d2330;color:#fff;padding:24px 32px}header h1{margin:0 0 4px;font-size:22px}header p{margin:0;color:#c9ced8}
main{max-width:1100px;margin:0 auto;padding:24px 16px 64px}
.card{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:18px 22px;margin-bottom:18px}
.card h2{margin:0 0 12px;font-size:17px}h4{margin:14px 0 6px;font-size:14px;color:var(--muted)}
.alert{display:flex;gap:12px;padding:10px 12px;border-radius:8px;margin-bottom:8px;border-left:4px solid}
.alert.l2{border-color:var(--crit);background:#fdf0ef}.alert.l1{border-color:var(--warn);background:#fdf7ec}.alert.l0{border-color:var(--info);background:#eef4fb}
.badge{font-size:11px;font-weight:600;text-transform:uppercase;padding:2px 8px;border-radius:99px;color:#fff;white-space:nowrap;height:fit-content}
.l2 .badge{background:var(--crit)}.l1 .badge{background:var(--warn)}.l0 .badge{background:var(--info)}
.alert small{color:var(--muted);display:block}
table{border-collapse:collapse;width:100%}th,td{text-align:left;padding:6px 8px;border-bottom:1px solid var(--line);vertical-align:top}
table.kv th{width:240px;color:var(--muted);font-weight:500}table.grid th{background:#f2f4f7;font-weight:600;position:sticky;top:0}
.scroll{overflow-x:auto;max-height:480px;overflow-y:auto}td{word-break:break-word}
details{border-top:1px solid var(--line);padding:10px 0}details summary{cursor:pointer;font-weight:600}
.st-ok{color:var(--ok);font-weight:600}.st-refusé,.st-simulé{color:var(--muted);font-weight:600}.st-erreur{color:var(--crit);font-weight:600}
code{font-size:12px;color:var(--muted)}.ok{color:var(--ok)}.step{margin:4px 0}
@media print{details{display:block}details>*{display:block}header{background:#fff;color:#000}}
</style></head><body>
<header><h1>Rapport de maintenance — {{.Machine}}</h1><p>{{.Date}} · {{.Mode}}{{if .OS}} · {{.OS}}{{end}}{{if .Model}} · {{.Model}}{{end}}{{if .DryRun}} · MODE SIMULATION{{end}}</p></header>
<main>
{{if .Summary}}<section class="card"><h2>Synthèse</h2>{{.Summary}}</section>{{end}}
<section class="card"><h2>Constats automatiques</h2>
{{range .Alerts}}<div class="alert l{{printf "%d" .Level}}"><span class="badge">{{.Level}}</span><div><b>{{.Area}}</b> — {{.Text}}{{if .Advice}}<small>{{.Advice}}</small>{{end}}</div></div>
{{else}}<p class="ok">Aucun problème détecté par les règles automatiques.</p>{{end}}
</section>
{{if .Compare}}<section class="card"><h2>Comparaison avec l'intervention du {{.PrevDate}}</h2>
<table class="grid"><tr><th>Mesure</th><th>Avant</th><th>Maintenant</th><th>Évolution</th></tr>
{{range .Compare}}<tr><td>{{.Label}}</td><td>{{.Before}}</td><td>{{.After}}</td><td>{{.Trend}}</td></tr>{{end}}</table></section>{{end}}
{{if .Actions}}<section class="card"><h2>Actions</h2><div class="scroll"><table class="grid"><tr><th>Heure</th><th>Action</th><th>Statut</th><th>Paramètres</th><th>Résultat</th></tr>
{{range .Actions}}<tr><td>{{.Time}}</td><td>{{.Label}}</td><td class="st-{{.Status}}">{{.Status}}</td><td><code>{{.Input}}</code></td><td><code>{{.Output}}</code></td></tr>{{end}}
</table></div></section>{{end}}
<section class="card"><h2>Détails des mesures</h2>
{{range .Sections}}<details><summary>{{.Title}}</summary>{{.Body}}</details>{{end}}
</section>
</main></body></html>`))
