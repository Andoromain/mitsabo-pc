package agent

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Andoromain/mitsabo-pc/internal/session"
	"github.com/Andoromain/mitsabo-pc/internal/tools"
)

type fakeUI struct {
	texts    []string
	confirms []string
	answer   bool
}

func (f *fakeUI) Assistant(t string)                    { f.texts = append(f.texts, t) }
func (f *fakeUI) ToolStart(*tools.Tool, map[string]any) {}
func (f *fakeUI) ToolEnd(session.Call)                  {}
func (f *fakeUI) Info(string)                           {}
func (f *fakeUI) Confirm(t *tools.Tool, _ map[string]any) bool {
	f.confirms = append(f.confirms, t.Name)
	return f.answer
}

// Faux serveur : 1) demande load_skill + kill_process, 2) répond en texte.
func TestLoop(t *testing.T) {
	step := 0
	var lastBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		lastBody = nil
		_ = json.Unmarshal(b, &lastBody)
		if r.Header.Get("x-api-key") != "k" || r.Header.Get("anthropic-version") == "" {
			t.Errorf("en-têtes manquants")
		}
		step++
		if step == 1 {
			io.WriteString(w, `{"content":[{"type":"text","text":"Je regarde."},
			 {"type":"tool_use","id":"t1","name":"load_skill","input":{"name":"pc-lent"}},
			 {"type":"tool_use","id":"t2","name":"kill_process","input":{"pid":1234,"name":"chrome.exe"}}],
			 "stop_reason":"tool_use","usage":{"input_tokens":10,"output_tokens":5}}`)
			return
		}
		io.WriteString(w, `{"content":[{"type":"text","text":"Terminé."}],"stop_reason":"end_turn","usage":{"input_tokens":20,"output_tokens":3}}`)
	}))
	defer srv.Close()

	s := session.New(t.TempDir(), false)
	defer s.Close()
	ui := &fakeUI{answer: false}
	skills := []Skill{{Name: "pc-lent", Description: "lent", Body: "PROCEDURE"}}
	a := New(&Client{APIKey: "k", Model: "m", MaxTokens: 100, BaseURL: srv.URL}, s, skills, ui, func() string { return "rien" })
	if err := a.Send(context.Background(), "le pc rame"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(ui.texts, "|") != "Je regarde.|Terminé." {
		t.Fatalf("textes : %v", ui.texts)
	}
	if len(ui.confirms) != 1 || ui.confirms[0] != "kill_process" {
		t.Fatalf("confirmations : %v", ui.confirms)
	}
	// Le 2e appel doit contenir les deux tool_result dans le dernier message user.
	msgs := lastBody["messages"].([]any)
	last := msgs[len(msgs)-1].(map[string]any)
	res := last["content"].([]any)
	if len(res) != 2 {
		t.Fatalf("résultats : %v", res)
	}
	r1 := res[0].(map[string]any)
	if r1["content"] != "PROCEDURE" || r1["tool_use_id"] != "t1" {
		t.Fatalf("skill : %v", r1)
	}
	r2 := res[1].(map[string]any)
	if !strings.Contains(r2["content"].(string), "refus") {
		t.Fatalf("refus attendu : %v", r2)
	}
	// Action refusée : enregistrée, rien exécuté, nom normalisé ?
	acts := s.Actions()
	if len(acts) != 1 || acts[0].Status != "refusé" {
		t.Fatalf("actions : %+v", acts)
	}
	// Outils déclarés avec cache_control sur le dernier.
	td := lastBody["tools"].([]any)
	if _, ok := td[len(td)-1].(map[string]any)["cache_control"]; !ok {
		t.Fatal("cache_control absent")
	}
	if a.Usage.In != 30 {
		t.Fatalf("usage : %+v", a.Usage)
	}
}

func TestValidationProtectedProcess(t *testing.T) {
	tl, _ := tools.Get("kill_process")
	_, err := tl.Run(context.Background(), map[string]any{"pid": float64(800), "name": "lsass.exe"})
	if err == nil || !strings.Contains(err.Error(), "protégé") {
		t.Fatalf("lsass devrait être refusé : %v", err)
	}
	tl, _ = tools.Get("set_power_plan")
	if _, err := tl.Run(context.Background(), map[string]any{"guid": "x; rm"}); err == nil {
		t.Fatal("GUID invalide accepté")
	}
}

func TestParseSkill(t *testing.T) {
	s := parseSkill("\uFEFF---\r\nname: x\r\ndescription: \"desc\"\r\n---\r\n# Corps\r\n")
	if s.Name != "x" || s.Description != "desc" || s.Body != "# Corps" {
		t.Fatalf("%+v", s)
	}
}

func TestLoadRealSkills(t *testing.T) {
	sk := LoadSkills("../../skills")
	if len(sk) != 3 {
		t.Fatalf("3 skills attendus, %d", len(sk))
	}
	for _, s := range sk {
		if s.Description == "" || len(s.Body) < 200 {
			t.Fatalf("skill incomplet : %s", s.Name)
		}
	}
}
