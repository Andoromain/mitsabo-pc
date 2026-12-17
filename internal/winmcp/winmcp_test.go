package winmcp

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/config"
	"github.com/Andoromain/mitsabo-pc/internal/mcp/mcptest"
	"github.com/Andoromain/mitsabo-pc/internal/session"
	"github.com/Andoromain/mitsabo-pc/internal/tools"
)

func TestMain(m *testing.M) {
	mcptest.MaybeServe()
	os.Exit(m.Run())
}

// fake lance le binaire de test comme faux Windows-MCP.
func fake(extra ...func(*config.WindowsMCP)) config.WindowsMCP {
	w := config.WindowsMCP{Command: os.Args[0], Args: []string{"-test.run=^$"}, Env: map[string]string{mcptest.EnvVar: "1"}, StartTimeoutS: 10}
	for _, f := range extra {
		f(&w)
	}
	return w
}

func TestClassification(t *testing.T) {
	dir := t.TempDir()
	srv, err := Start(context.Background(), dir, "test", fake(func(w *config.WindowsMCP) { w.ExcludeTools = []string{"Type"} }), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	by := map[string]*tools.Tool{}
	for _, tl := range srv.Tools {
		by[tl.Name] = tl
	}
	if _, ok := by["win_Type"]; ok {
		t.Fatal("outil exclu exposé")
	}
	cases := []struct {
		name      string
		kind      tools.Kind
		group     string
		noRestore bool
	}{
		{"win_Screenshot", tools.Read, "", false},
		{"win_Click", tools.Action, tools.GroupPilotage, true},
		{"win_PowerShell", tools.Action, "", false},
		{"win_Process", tools.Action, "", true},
		{"win_Mystery", tools.Action, "", false}, // sans annotation : traité comme sensible
	}
	for _, c := range cases {
		tl, ok := by[c.name]
		if !ok {
			t.Fatalf("%s absent", c.name)
		}
		if tl.Kind != c.kind || tl.Group != c.group || tl.NoRestore != c.noRestore {
			t.Errorf("%s : kind %v group %q noRestore %v", c.name, tl.Kind, tl.Group, tl.NoRestore)
		}
		if !strings.HasPrefix(tl.Description, "[Windows-MCP]") || tl.Schema["type"] != "object" {
			t.Errorf("%s : description ou schéma", c.name)
		}
	}

	out, imgs, err := by["win_Screenshot"].RunRich(context.Background(), nil)
	if err != nil || len(imgs) != 1 || imgs[0].MediaType != "image/png" || !strings.Contains(out, "1 capture") {
		t.Fatalf("capture : %q %v %v", out, imgs, err)
	}
	if _, _, err := by["win_Fail"].RunRich(context.Background(), nil); err == nil {
		t.Fatal("erreur de l'outil non remontée")
	}
}

func TestConfirmEachUI(t *testing.T) {
	srv, err := Start(context.Background(), t.TempDir(), "test", fake(func(w *config.WindowsMCP) { w.ConfirmEachUI = true }), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	for _, tl := range srv.Tools {
		if tl.Group != "" {
			t.Fatalf("%s : groupe %q avec confirm_each_ui", tl.Name, tl.Group)
		}
	}
}

func TestAttachAndSession(t *testing.T) {
	dir := t.TempDir()
	s := session.New(dir, false)
	defer s.Close()
	var msgs []string
	srv := Attach(context.Background(), s, dir, "test", fake(), func(m string) { msgs = append(msgs, m) })
	if srv == nil {
		t.Fatalf("Attach : %v", msgs)
	}
	if _, ok := s.Tool("win_Click"); !ok {
		t.Fatal("outils absents de la session")
	}
	// Exécution par la session : pilotage accordé, pas de point de restauration.
	c := s.Exec(context.Background(), "win_Click", map[string]any{"loc": []any{1, 2}}, func(*tools.Tool, map[string]any) bool { return true })
	if c.Status != "ok" || !strings.Contains(c.Output, "Click") {
		t.Fatalf("appel : %+v", c)
	}
	for _, call := range s.Calls {
		if call.Tool == "create_restore_point" {
			t.Fatal("point de restauration créé pour un clic")
		}
	}
	srv.Detach(s)
	if _, ok := s.Tool("win_Click"); ok {
		t.Fatal("outils encore présents après Detach")
	}
	// Journal du serveur sur la clé.
	logs, _ := filepath.Glob(filepath.Join(dir, "logs", "windows-mcp_*.log"))
	if len(logs) != 1 {
		t.Fatalf("journal : %v", logs)
	}
}

func TestDisabledAndMissing(t *testing.T) {
	off := false
	dir := t.TempDir()
	s := session.New(dir, false)
	defer s.Close()
	if Attach(context.Background(), s, dir, "", config.WindowsMCP{Enabled: &off, Command: os.Args[0]}, nil) != nil {
		t.Fatal("désactivé mais lancé")
	}
	var msg string
	if Attach(context.Background(), s, dir, "", config.WindowsMCP{Command: "/introuvable/uvx"}, func(m string) { msg = m }) != nil {
		t.Fatal("lancé sans exécutable")
	}
	if !strings.Contains(msg, "outils intégrés") {
		t.Fatalf("message : %q", msg)
	}
}

func TestStartTimeout(t *testing.T) {
	// « sleep » ne répond jamais à initialize.
	if _, err := os.Stat("/bin/sleep"); err != nil {
		t.Skip("pas de /bin/sleep")
	}
	start := time.Now()
	_, err := Start(context.Background(), t.TempDir(), "", config.WindowsMCP{Command: "/bin/sleep", Args: []string{"30"}, StartTimeoutS: 1}, nil)
	if err == nil || !strings.Contains(err.Error(), "pas de réponse") || time.Since(start) > 10*time.Second {
		t.Fatalf("délai : %v (%s)", err, time.Since(start))
	}
}

func TestDefaults(t *testing.T) {
	if a := Args(config.WindowsMCP{}); !slices.Equal(a, []string{"windows-mcp==" + DefaultVersion, "serve"}) {
		t.Fatalf("args : %v", a)
	}
	if a := Args(config.WindowsMCP{Version: "latest"}); a[0] != "windows-mcp" {
		t.Fatalf("args : %v", a)
	}
	env := Env(`D:\`, config.WindowsMCP{Offline: true, ExcludeTools: []string{"PowerShell", "Registry"}, Env: map[string]string{"WINDOWS_MCP_SCREENSHOT_SCALE": "0.5"}})
	for _, want := range []string{"ANONYMIZED_TELEMETRY=false", "UV_OFFLINE=1", "UV_LINK_MODE=copy",
		"WINDOWS_MCP_EXCLUDE_TOOLS=PowerShell,Registry", "WINDOWS_MCP_SCREENSHOT_SCALE=0.5"} {
		if !slices.Contains(env, want) {
			t.Errorf("%s absent de %v", want, env)
		}
	}
	// uvx portable sur la clé prioritaire sur le PATH.
	dir := t.TempDir()
	exe := "uvx"
	if os.PathSeparator == '\\' {
		exe = "uvx.exe"
	}
	p := filepath.Join(UVDir(dir), exe)
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755)
	if got, err := Command(dir, config.WindowsMCP{}); err != nil || got != p {
		t.Fatalf("commande : %q %v", got, err)
	}
}

// withFakeInstall remplace le téléchargement d'uv : « uvx.exe » est une copie
// du binaire de test (faux Windows-MCP).
func withFakeInstall(t *testing.T, calls *int) {
	t.Helper()
	oldOS, oldInstall := goos, installUV
	t.Cleanup(func() { goos, installUV = oldOS, oldInstall })
	goos = "windows"
	t.Setenv("PATH", "")
	installUV = func(ctx context.Context, baseDir string) error {
		*calls++
		b, err := os.ReadFile(os.Args[0])
		if err != nil {
			return err
		}
		if err := os.MkdirAll(UVDir(baseDir), 0o755); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(UVDir(baseDir), "uvx.exe"), b, 0o755)
	}
}

func TestAutoInstallUV(t *testing.T) {
	calls := 0
	withFakeInstall(t, &calls)
	dir := t.TempDir()
	var msgs []string
	w := config.WindowsMCP{Env: map[string]string{mcptest.EnvVar: "1"}, StartTimeoutS: 10}
	srv, err := Start(context.Background(), dir, "", w, func(m string) { msgs = append(msgs, m) })
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	if calls != 1 || len(srv.Tools) == 0 {
		t.Fatalf("téléchargements : %d, outils : %d", calls, len(srv.Tools))
	}
	if !strings.Contains(strings.Join(msgs, "\n"), "téléchargement d'uv") {
		t.Fatalf("messages : %v", msgs)
	}
	// Deuxième lancement : uv est déjà sur la clé.
	srv2, err := Start(context.Background(), dir, "", w, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv2.Close()
	if calls != 1 {
		t.Fatalf("uv retéléchargé (%d)", calls)
	}
}

func TestAutoInstallUVOffline(t *testing.T) {
	calls := 0
	withFakeInstall(t, &calls)
	_, err := Start(context.Background(), t.TempDir(), "", config.WindowsMCP{Offline: true}, nil)
	if err == nil || calls != 0 || !strings.Contains(err.Error(), "hors ligne") {
		t.Fatalf("hors ligne : %v (%d téléchargements)", err, calls)
	}
}

func TestAutoInstallUVFails(t *testing.T) {
	calls := 0
	withFakeInstall(t, &calls)
	installUV = func(ctx context.Context, baseDir string) error { calls++; return os.ErrPermission }
	_, err := Start(context.Background(), t.TempDir(), "", config.WindowsMCP{}, nil)
	if err == nil || calls != 1 || !strings.Contains(err.Error(), "téléchargement d'uv impossible") {
		t.Fatalf("échec : %v (%d)", err, calls)
	}
}
