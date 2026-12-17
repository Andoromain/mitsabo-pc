package uvportable

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// fakeRelease sert une release GitHub. digest vide : seul le fichier .sha256 donne l'empreinte.
func fakeRelease(t *testing.T, archive []byte, digest, sumFile string) Source {
	t.Helper()
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	dl := srv.URL + "/download/" + Version + "/"
	mux.HandleFunc("/api/"+Version, func(w http.ResponseWriter, r *http.Request) {
		assets := []map[string]string{{"name": Asset, "browser_download_url": dl + Asset, "digest": digest}}
		if sumFile != "" {
			assets = append(assets, map[string]string{"name": Asset + ".sha256", "browser_download_url": dl + Asset + ".sha256"})
		}
		json.NewEncoder(w).Encode(map[string]any{"assets": assets})
	})
	mux.HandleFunc("/download/"+Version+"/"+Asset, func(w http.ResponseWriter, r *http.Request) { w.Write(archive) })
	mux.HandleFunc("/download/"+Version+"/"+Asset+".sha256", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(sumFile)) })
	return Source{API: srv.URL + "/api/", Prefix: srv.URL + "/download/", Client: srv.Client()}
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func TestInstallDigest(t *testing.T) {
	archive := makeZip(t, map[string]string{
		"uv-x86_64-pc-windows-msvc/uv.exe":  "UV",
		"uv-x86_64-pc-windows-msvc/uvx.exe": "UVX",
		"uvw.exe":                           "UVW",
		"README.md":                         "non extrait",
		"../evil.exe":                       "non extrait",
	})
	base := t.TempDir()
	st, err := Install(context.Background(), base, fakeRelease(t, archive, "sha256:"+sha(archive), ""))
	if err != nil {
		t.Fatal(err)
	}
	if !st.Installed || st.Version != Version {
		t.Fatalf("statut %+v", st)
	}
	for name, want := range map[string]string{"uv.exe": "UV", "uvx.exe": "UVX", "uvw.exe": "UVW"} {
		b, err := os.ReadFile(filepath.Join(Dir(base), name))
		if err != nil || string(b) != want {
			t.Fatalf("%s : %q, %v", name, b, err)
		}
	}
	entries, _ := os.ReadDir(Dir(base))
	for _, e := range entries {
		switch e.Name() {
		case "uv.exe", "uvx.exe", "uvw.exe", "VERSION":
		default:
			t.Errorf("fichier inattendu : %s", e.Name())
		}
	}
	if _, err := os.Stat(filepath.Join(base, "tools", "evil.exe")); err == nil {
		t.Error("chemin ../ suivi")
	}
}

func TestInstallSumFile(t *testing.T) {
	archive := makeZip(t, map[string]string{"uv.exe": "UV", "uvx.exe": "UVX"})
	base := t.TempDir()
	src := fakeRelease(t, archive, "", strings.ToUpper(sha(archive))+" *"+Asset+"\n")
	if _, err := Install(context.Background(), base, src); err != nil {
		t.Fatal(err)
	}
	if !GetStatus(base).Installed {
		t.Fatal("uvx.exe absent")
	}
}

func TestInstallBadHash(t *testing.T) {
	archive := makeZip(t, map[string]string{"uv.exe": "UV", "uvx.exe": "UVX"})
	base := t.TempDir()
	_, err := Install(context.Background(), base, fakeRelease(t, archive, "sha256:"+strings.Repeat("0", 64), ""))
	if err == nil || !strings.Contains(err.Error(), "empreinte") {
		t.Fatalf("erreur attendue, reçu %v", err)
	}
	if GetStatus(base).Installed {
		t.Fatal("archive rejetée mais uvx.exe extrait")
	}
}

func TestInstallNoHash(t *testing.T) {
	archive := makeZip(t, map[string]string{"uv.exe": "UV", "uvx.exe": "UVX"})
	_, err := Install(context.Background(), t.TempDir(), fakeRelease(t, archive, "", ""))
	if err == nil || !strings.Contains(err.Error(), "introuvable") {
		t.Fatalf("erreur attendue, reçu %v", err)
	}
}

func TestInstallMissingExe(t *testing.T) {
	archive := makeZip(t, map[string]string{"uv.exe": "UV"})
	_, err := Install(context.Background(), t.TempDir(), fakeRelease(t, archive, "sha256:"+sha(archive), ""))
	if err == nil || !strings.Contains(err.Error(), "uvx.exe") {
		t.Fatalf("erreur attendue, reçu %v", err)
	}
}

func TestInstallForeignURL(t *testing.T) {
	archive := makeZip(t, map[string]string{"uv.exe": "UV", "uvx.exe": "UVX"})
	src := fakeRelease(t, archive, "sha256:"+sha(archive), "")
	src.Prefix = "https://github.com/astral-sh/uv/releases/download/"
	_, err := Install(context.Background(), t.TempDir(), src)
	if err == nil || !strings.Contains(err.Error(), "adresse inattendue") {
		t.Fatalf("erreur attendue, reçu %v", err)
	}
}
