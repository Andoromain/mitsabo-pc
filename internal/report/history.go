package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/session"
)

// Snapshot est enregistré en JSON à chaque rapport, pour l'historique machine.
type Snapshot struct {
	Date    time.Time         `json:"date"`
	Machine string            `json:"machine"`
	Mode    string            `json:"mode"`
	Alerts  []Alert           `json:"alerts"`
	Metrics Metrics           `json:"metrics"`
	Actions []string          `json:"actions"`
	Summary string            `json:"summary,omitempty"`
	Raw     map[string]string `json:"raw,omitempty"`
}

// MachineDir : rapports/<NOM-PC>/ sur la clé.
func MachineDir(baseDir, machine string) string {
	return filepath.Join(baseDir, "rapports", safeName(machine))
}

func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?* `, r) {
			return '_'
		}
		return r
	}, s)
}

// LoadHistory lit les snapshots précédents (du plus récent au plus ancien).
func LoadHistory(baseDir, machine string) []Snapshot {
	files, _ := filepath.Glob(filepath.Join(MachineDir(baseDir, machine), "*.json"))
	var out []Snapshot
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var s Snapshot
		if json.Unmarshal(b, &s) == nil {
			s.Raw = nil
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.After(out[j].Date) })
	return out
}

// HistoryText : résumé texte de l'historique, pour l'outil get_machine_history.
func HistoryText(baseDir, machine string) string {
	h := LoadHistory(baseDir, machine)
	if len(h) == 0 {
		return "Aucune intervention précédente enregistrée sur ce PC."
	}
	if len(h) > 5 {
		h = h[:5]
	}
	var sb strings.Builder
	for _, s := range h {
		fmt.Fprintf(&sb, "== %s (%s)\n", s.Date.Format("2006-01-02 15:04"), s.Mode)
		b, _ := json.Marshal(s.Metrics)
		sb.WriteString("Mesures : " + string(b) + "\n")
		for _, a := range s.Alerts {
			fmt.Fprintf(&sb, "- [%s] %s\n", a.Level, a.Text)
		}
		if len(s.Actions) > 0 {
			sb.WriteString("Actions : " + strings.Join(s.Actions, " ; ") + "\n")
		}
	}
	return sb.String()
}

// BuildSnapshot construit le snapshot de la session courante.
func BuildSnapshot(s *session.Session, mode string) Snapshot {
	alerts, met := Analyze(s.Latest)
	snap := Snapshot{Date: s.Start, Machine: s.Machine, Mode: mode, Alerts: alerts, Metrics: met, Summary: s.Summary, Raw: s.Latest}
	for _, c := range s.Actions() {
		snap.Actions = append(snap.Actions, fmt.Sprintf("%s (%s)", c.Label, c.Status))
	}
	return snap
}

// Save écrit le snapshot JSON et le rapport HTML. Renvoie le chemin du HTML.
func Save(s *session.Session, mode string) (string, error) {
	dir := MachineDir(s.BaseDir, s.Machine)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	prev := LoadHistory(s.BaseDir, s.Machine)
	snap := BuildSnapshot(s, mode)
	stamp := s.Start.Format("2006-01-02_15-04-05")
	b, _ := json.MarshalIndent(snap, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, stamp+".json"), b, 0o644); err != nil {
		return "", err
	}
	var previous *Snapshot
	for i := range prev {
		if !prev[i].Date.Equal(snap.Date) {
			previous = &prev[i]
			break
		}
	}
	html, err := RenderHTML(s, snap, previous)
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, stamp+".html")
	return p, os.WriteFile(p, []byte(html), 0o644)
}
