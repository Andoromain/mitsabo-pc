package agent

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/Andoromain/mitsabo-pc/internal/config"
	"github.com/Andoromain/mitsabo-pc/internal/mcp/mcptest"
	"github.com/Andoromain/mitsabo-pc/internal/session"
	"github.com/Andoromain/mitsabo-pc/internal/tools"
	"github.com/Andoromain/mitsabo-pc/internal/winmcp"
)

func TestMain(m *testing.M) {
	mcptest.MaybeServe()
	os.Exit(m.Run())
}

// Le modèle voit l'écran, clique deux fois (un seul accord), puis
// demande win_Process (accord à chaque appel, ici refusé).
func TestWindowsMCPLoop(t *testing.T) {
	step := 0
	var bodies []map[string]any
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(b, &body)
		bodies = append(bodies, body)
		step++
		switch step {
		case 1:
			io.WriteString(w, `{"content":[{"type":"tool_use","id":"s1","name":"win_Screenshot","input":{}}],"stop_reason":"tool_use","usage":{}}`)
		case 2:
			io.WriteString(w, `{"content":[{"type":"tool_use","id":"c1","name":"win_Click","input":{"loc":[1,2]}},
				{"type":"tool_use","id":"c2","name":"win_Click","input":{"loc":[3,4]}}],"stop_reason":"tool_use","usage":{}}`)
		case 3:
			io.WriteString(w, `{"content":[{"type":"tool_use","id":"p1","name":"win_Process","input":{"mode":"kill"}}],"stop_reason":"tool_use","usage":{}}`)
		default:
			io.WriteString(w, `{"content":[{"type":"text","text":"Fini."}],"stop_reason":"end_turn","usage":{}}`)
		}
	}))
	defer api.Close()

	dir := t.TempDir()
	s := session.New(dir, false)
	defer s.Close()
	w := config.WindowsMCP{Command: os.Args[0], Args: []string{"-test.run=^$"}, Env: map[string]string{mcptest.EnvVar: "1"}, StartTimeoutS: 10}
	srv := winmcp.Attach(context.Background(), s, dir, "test", w, nil)
	if srv == nil {
		t.Fatal("faux Windows-MCP non démarré")
	}
	defer srv.Detach(s)

	ui := &fakeUI{answer: true}
	a := New(&Client{APIKey: "k", Model: "m", MaxTokens: 100, BaseURL: api.URL}, s, nil, ui, nil)
	refuseProcess := &refuser{fakeUI: ui, refuse: "win_Process"}
	a.UI = refuseProcess
	if err := a.Send(context.Background(), "regarde l'écran"); err != nil {
		t.Fatal(err)
	}

	// Outils et consignes Windows-MCP envoyés au modèle.
	first := bodies[0]
	sys, _ := json.Marshal(first["system"])
	if !strings.Contains(string(sys), "Windows-MCP est actif") {
		t.Fatal("consignes Windows-MCP absentes du prompt système")
	}
	td, _ := json.Marshal(first["tools"])
	if !strings.Contains(string(td), `"win_Click"`) || !strings.Contains(string(td), "[ACTION") {
		t.Fatal("outils win_ absents")
	}

	// La capture d'écran arrive en bloc image dans le tool_result.
	res := lastToolResults(bodies[1])
	blocks, _ := res[0]["content"].([]any)
	if len(blocks) != 2 || blocks[1].(map[string]any)["type"] != "image" {
		t.Fatalf("image attendue : %v", res[0])
	}
	src := blocks[1].(map[string]any)["source"].(map[string]any)
	if src["type"] != "base64" || src["media_type"] != "image/png" || src["data"] == "" {
		t.Fatalf("source : %v", src)
	}

	// Deux clics, un seul accord ; win_Process demandé et refusé.
	if strings.Join(ui.confirms, ",") != "win_Click,win_Process" {
		t.Fatalf("confirmations : %v", ui.confirms)
	}
	res = lastToolResults(bodies[3])
	if c, _ := res[0]["content"].(string); !strings.Contains(c, "refus") {
		t.Fatalf("refus attendu : %v", res[0])
	}
}

type refuser struct {
	*fakeUI
	refuse string
}

func (r *refuser) Confirm(t *tools.Tool, in map[string]any) bool {
	r.fakeUI.Confirm(t, in)
	return t.Name != r.refuse
}

func lastToolResults(body map[string]any) []map[string]any {
	msgs := body["messages"].([]any)
	last := msgs[len(msgs)-1].(map[string]any)
	var out []map[string]any
	for _, b := range last["content"].([]any) {
		out = append(out, b.(map[string]any))
	}
	return out
}

func TestPruneImages(t *testing.T) {
	img := func() []map[string]any {
		return []map[string]any{{"type": "text", "text": "x"}, {"type": "image", "source": map[string]any{}}}
	}
	var msgs []message
	for i := 0; i < 5; i++ {
		msgs = append(msgs, message{Role: "user", Content: []map[string]any{{"type": "tool_result", "content": img()}}})
	}
	pruneImages(msgs, 3)
	kept := 0
	for i, m := range msgs {
		b := m.Content.([]map[string]any)[0]["content"].([]map[string]any)[1]
		if b["type"] == "image" {
			kept++
			if i < 2 {
				t.Fatalf("image ancienne gardée (%d)", i)
			}
		}
	}
	if kept != 3 {
		t.Fatalf("%d images gardées", kept)
	}
}
