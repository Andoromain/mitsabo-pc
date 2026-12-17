package mcp

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/mcp/mcptest"
)

func TestMain(m *testing.M) {
	mcptest.MaybeServe()
	os.Exit(m.Run())
}

func start(t *testing.T) *Client {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, err := Start(ctx, Options{Command: os.Args[0], Args: []string{"-test.run=^$"}, Env: []string{mcptest.EnvVar + "=1"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func TestHandshakeAndTools(t *testing.T) {
	c := start(t)
	if c.ServerName != "faux-windows-mcp" || c.ServerVersion != "9.9" {
		t.Fatalf("serveur : %q %q", c.ServerName, c.ServerVersion)
	}
	ctx := context.Background()
	list, err := c.ListTools(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 9 {
		t.Fatalf("pagination : %d outils", len(list))
	}
	if !list[0].ReadOnly() || list[1].ReadOnly() || list[5].ReadOnly() {
		t.Fatal("annotations mal lues")
	}

	r, err := c.CallTool(ctx, "Screenshot", nil)
	if err != nil || len(r.Content) != 2 || r.Content[1].Type != "image" || r.Content[1].Data == "" {
		t.Fatalf("capture : %+v %v", r, err)
	}
	r, err = c.CallTool(ctx, "Click", map[string]any{"loc": []int{10, 20}})
	if err != nil || r.Content[0].Text != `Click {"loc":[10,20]}` {
		t.Fatalf("clic : %+v %v", r, err)
	}
	r, err = c.CallTool(ctx, "Fail", nil)
	if err != nil || !r.IsError {
		t.Fatalf("erreur d'outil attendue : %+v %v", r, err)
	}
	// Le client a répondu au ping envoyé par le serveur pendant initialize.
	r, _ = c.CallTool(ctx, "PingCheck", nil)
	if r.Content[0].Text != "true" {
		t.Fatal("ping du serveur sans réponse")
	}
}

func TestCancelAndClose(t *testing.T) {
	c := start(t)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := c.CallTool(ctx, "Slow", nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("délai attendu : %v", err)
	}
	// La connexion reste utilisable après une annulation.
	if _, err := c.CallTool(context.Background(), "Click", nil); err != nil {
		t.Fatal(err)
	}
	c.Close()
	select {
	case <-c.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("serveur toujours actif")
	}
	if _, err := c.CallTool(context.Background(), "Click", nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("ErrClosed attendu : %v", err)
	}
}

func TestStartFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Programme qui s'arrête aussitôt sans parler MCP.
	_, err := Start(ctx, Options{Command: os.Args[0], Args: []string{"-test.run=^$"}})
	if err == nil {
		t.Fatal("erreur attendue")
	}
	if _, err := Start(ctx, Options{Command: "introuvable-xyz"}); err == nil {
		t.Fatal("erreur attendue")
	}
}
