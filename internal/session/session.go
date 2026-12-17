// Package session exécute les outils pour une intervention et garde la trace
// de tout ce qui a été fait (journal, résultats, actions). Partagé par
// l'agent, le diagnostic rapide et la future interface graphique.
package session

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/tools"
)

// Call est une exécution d'outil enregistrée.
type Call struct {
	Time     time.Time      `json:"time"`
	Tool     string         `json:"tool"`
	Label    string         `json:"label"`
	Kind     string         `json:"kind"` // "lecture" ou "action"
	Input    map[string]any `json:"input,omitempty"`
	Output   string         `json:"output"`
	Error    string         `json:"error,omitempty"`
	Status   string         `json:"status"` // ok, erreur, refusé, simulé
	Duration float64        `json:"duration_s"`
	// Images : captures d'écran renvoyées au modèle (pas dans le journal).
	Images []tools.Image `json:"-"`
}

// Confirmer demande l'accord du technicien avant une action.
type Confirmer func(t *tools.Tool, input map[string]any) bool

// Session regroupe une intervention sur une machine.
type Session struct {
	Machine string
	Start   time.Time
	DryRun  bool
	BaseDir string           // dossier de l'exécutable (clé USB)
	OnInfo  func(msg string) // messages d'information (point de restauration…)

	mu          sync.Mutex
	Calls       []Call
	Latest      map[string]string // dernier résultat brut par outil
	Summary     string            // synthèse finale (agent)
	extra       map[string]*tools.Tool
	restoreDone bool
	logFile     *os.File
}

// New crée une session et ouvre le journal JSONL dans logs/.
func New(baseDir string, dryRun bool) *Session {
	host, _ := os.Hostname()
	if host == "" {
		host = "PC"
	}
	s := &Session{Machine: host, Start: time.Now(), DryRun: dryRun, BaseDir: baseDir, Latest: map[string]string{}}
	dir := filepath.Join(baseDir, "logs")
	if os.MkdirAll(dir, 0o755) == nil {
		name := fmt.Sprintf("%s_%s.jsonl", host, s.Start.Format("2006-01-02_15-04-05"))
		s.logFile, _ = os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	}
	return s
}

// Close ferme le journal.
func (s *Session) Close() {
	if s.logFile != nil {
		s.logFile.Close()
	}
}

// AddTools ajoute des outils externes (Windows-MCP) à cette session.
func (s *Session) AddTools(ts ...*tools.Tool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.extra == nil {
		s.extra = map[string]*tools.Tool{}
	}
	for _, t := range ts {
		s.extra[t.Name] = t
	}
}

// RemoveTools retire les outils externes (serveur arrêté).
func (s *Session) RemoveTools() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.extra = nil
}

// Tool cherche un outil : outils intégrés puis outils externes de la session.
func (s *Session) Tool(name string) (*tools.Tool, bool) {
	if t, ok := tools.Get(name); ok {
		return t, true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.extra[name]
	return t, ok
}

// ExtraTools renvoie les outils externes de la session, triés par nom.
func (s *Session) ExtraTools() []*tools.Tool {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*tools.Tool, 0, len(s.extra))
	for _, t := range s.extra {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// MaxOutput limite la taille d'un résultat renvoyé au modèle.
const MaxOutput = 14000

// Exec lance un outil. Pour une action : confirmation, point de restauration
// automatique avant la première action, mode simulation.
func (s *Session) Exec(ctx context.Context, name string, input map[string]any, confirm Confirmer) Call {
	t, ok := s.Tool(name)
	if !ok {
		return s.record(Call{Time: time.Now(), Tool: name, Status: "erreur", Error: "outil inconnu"})
	}
	c := Call{Time: time.Now(), Tool: name, Label: t.Label, Kind: "lecture", Input: input}
	var rpWarning string
	if t.Kind == tools.Action {
		c.Kind = "action"
		if confirm == nil || !confirm(t, input) {
			c.Status = "refusé"
			c.Output = `{"refused":true,"message":"Action refusée par le technicien. Ne pas la relancer sans nouvelle demande."}`
			return s.record(c)
		}
		if s.DryRun {
			c.Status = "simulé"
			c.Output = `{"dry_run":true,"message":"Mode simulation : action non exécutée."}`
			return s.record(c)
		}
		if name != "create_restore_point" && !t.NoRestore && !s.restoreDone {
			if s.OnInfo != nil {
				s.OnInfo("Création d'un point de restauration avant la première action…")
			}
			rp := s.record(s.execRaw(ctx, "create_restore_point", map[string]any{"description": "Mitsabo PC avant intervention"}))
			var r map[string]any
			_ = json.Unmarshal([]byte(rp.Output), &r)
			if rp.Status != "ok" || (r["created"] != true && r["last_point_date"] == nil) {
				msg := rp.Error
				if e, ok := r["error"].(string); ok {
					msg += " " + e
				}
				rpWarning = "Aucun point de restauration n'a pu être créé ni trouvé (" + msg + "). Prévenir le technicien."
			}
		}
		if name == "create_restore_point" {
			s.restoreDone = true
		}
	}
	start := time.Now()
	out, imgs, err := t.RunRich(ctx, input)
	c.Duration = time.Since(start).Seconds()
	c.Output = out
	c.Images = imgs
	c.Status = "ok"
	if err != nil {
		c.Status = "erreur"
		c.Error = err.Error()
	} else if hasErrorField(out) {
		c.Status = "erreur"
	}
	if rpWarning != "" {
		c.Output = fmt.Sprintf(`{"warning":%q,"result":%s}`, rpWarning, orNull(c.Output))
	}
	return s.record(c)
}

// execRaw lance un outil sans confirmation (usage interne : point de restauration).
func (s *Session) execRaw(ctx context.Context, name string, input map[string]any) Call {
	t, _ := tools.Get(name)
	s.restoreDone = true
	start := time.Now()
	out, err := t.Run(ctx, input)
	c := Call{Time: start, Tool: name, Label: t.Label + " (automatique)", Kind: "action", Input: input, Output: out, Status: "ok", Duration: time.Since(start).Seconds()}
	if err != nil {
		c.Status, c.Error = "erreur", err.Error()
	}
	return c
}

func (s *Session) record(c Call) Call {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Calls = append(s.Calls, c)
	if c.Status == "ok" && c.Kind == "lecture" {
		s.Latest[c.Tool] = c.Output
	}
	if s.logFile != nil {
		b, _ := json.Marshal(c)
		s.logFile.Write(append(b, '\n'))
	}
	return c
}

// Actions renvoie les actions de la session (exécutées, refusées, simulées).
func (s *Session) Actions() []Call {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Call
	for _, c := range s.Calls {
		if c.Kind == "action" {
			out = append(out, c)
		}
	}
	return out
}

func hasErrorField(out string) bool {
	var m map[string]any
	if json.Unmarshal([]byte(out), &m) != nil {
		return false
	}
	if _, ok := m["error"]; ok {
		return true
	}
	if v, ok := m["ok"].(bool); ok && !v {
		return true
	}
	return false
}

func orNull(s string) string {
	if json.Valid([]byte(s)) {
		return s
	}
	b, _ := json.Marshal(s)
	return string(b)
}

// LatestCopy renvoie une copie des derniers résultats (sûr en concurrence).
func (s *Session) LatestCopy() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := make(map[string]string, len(s.Latest))
	for k, v := range s.Latest {
		m[k] = v
	}
	return m
}
