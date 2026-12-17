// Package uvportable installe uv (https://github.com/astral-sh/uv, licence
// MIT/Apache-2.0) sur la clé, dans tools\uv. uv sert à lancer Windows-MCP.
// Il n'est pas redistribué avec Mitsabo PC : il est téléchargé depuis la
// release officielle sur GitHub, à une version épinglée, et son empreinte
// SHA-256 est vérifiée avant extraction.
package uvportable

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Version : version d'uv téléchargée (épinglée).
const Version = "0.13.17"

// Asset : archive d'uv pour Windows x64.
const Asset = "uv-x86_64-pc-windows-msvc.zip"

// Files : exécutables extraits de l'archive.
var Files = []string{"uv.exe", "uvx.exe", "uvw.exe"}

// maxZip : taille maximale acceptée pour l'archive (≈ 20 Mo en pratique).
const maxZip = 200 << 20

// Dir : dossier d'uv sur la clé.
func Dir(base string) string { return filepath.Join(base, "tools", "uv") }

// Status : état de l'installation.
type Status struct {
	Installed bool   `json:"installed"`
	Dir       string `json:"dir"`
	Version   string `json:"version,omitempty"`
	// DownloadMB : taille de l'archive téléchargée (installation seulement).
	DownloadMB int64 `json:"download_mb,omitempty"`
}

// GetStatus inspecte le dossier.
func GetStatus(base string) Status {
	s := Status{Dir: Dir(base)}
	st, err := os.Stat(filepath.Join(s.Dir, "uvx.exe"))
	s.Installed = err == nil && !st.IsDir()
	if b, err := os.ReadFile(filepath.Join(s.Dir, "VERSION")); err == nil {
		s.Version = strings.TrimSpace(string(b))
	}
	return s
}

// Source : où chercher la release. Le zéro vaut la release officielle.
type Source struct {
	// API : URL de l'API GitHub pour la release (tag ajouté à la fin).
	API string
	// Prefix : début obligatoire de l'adresse de téléchargement.
	Prefix string
	Client *http.Client
}

// Official : release officielle d'uv sur GitHub.
var Official = Source{
	API:    "https://api.github.com/repos/astral-sh/uv/releases/tags/",
	Prefix: "https://github.com/astral-sh/uv/releases/download/",
}

type release struct {
	Assets []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

// Install télécharge uv Version et l'extrait dans Dir(base).
func Install(ctx context.Context, base string, src Source) (Status, error) {
	if src.API == "" {
		src = Official
	}
	if src.Client == nil {
		src.Client = &http.Client{Timeout: 10 * time.Minute, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}
	}
	var rel release
	if err := getJSON(ctx, src, src.API+Version, &rel); err != nil {
		return Status{}, fmt.Errorf("release uv %s : %w", Version, err)
	}
	var url, sum, sumURL string
	for _, a := range rel.Assets {
		switch a.Name {
		case Asset:
			url = a.URL
			if d, ok := strings.CutPrefix(a.Digest, "sha256:"); ok {
				sum = d
			}
		case Asset + ".sha256":
			sumURL = a.URL
		}
	}
	if url == "" {
		return Status{}, fmt.Errorf("archive %s absente de la release uv %s", Asset, Version)
	}
	if sum == "" && sumURL != "" {
		b, err := get(ctx, src, sumURL, 4096, true)
		if err != nil {
			return Status{}, fmt.Errorf("empreinte uv : %w", err)
		}
		if f := strings.Fields(string(b)); len(f) > 0 {
			sum = f[0]
		}
	}
	sum = strings.ToLower(strings.TrimSpace(sum))
	if len(sum) != 64 {
		return Status{}, errors.New("empreinte SHA-256 d'uv introuvable : téléchargement annulé")
	}
	dir := Dir(base)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Status{}, err
	}
	tmp, err := os.CreateTemp(dir, "dl-*.zip")
	if err != nil {
		return Status{}, err
	}
	defer os.Remove(tmp.Name())
	n, got, err := download(ctx, src, url, tmp)
	tmp.Close()
	if err != nil {
		return Status{}, err
	}
	if got != sum {
		return Status{}, fmt.Errorf("empreinte d'uv incorrecte (%s attendu, %s reçu) : fichier rejeté", sum, got)
	}
	if err := extract(tmp.Name(), dir); err != nil {
		return Status{}, err
	}
	_ = os.WriteFile(filepath.Join(dir, "VERSION"), []byte(Version+"\n"), 0o644)
	st := GetStatus(base)
	st.DownloadMB = n >> 20
	return st, nil
}

func checkURL(src Source, url string) error {
	if !strings.HasPrefix(url, src.Prefix) {
		return fmt.Errorf("adresse inattendue : %s", url)
	}
	return nil
}

// request fait un GET. check : l'adresse vient de la réponse de l'API et
// doit pointer vers la release officielle.
func request(ctx context.Context, src Source, url string, check bool) (*http.Response, error) {
	if check {
		if err := checkURL(src, url); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MitsaboPC")
	resp, err := src.Client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return resp, nil
}

func get(ctx context.Context, src Source, url string, limit int64, check bool) ([]byte, error) {
	resp, err := request(ctx, src, url, check)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

func getJSON(ctx context.Context, src Source, url string, v any) error {
	b, err := get(ctx, src, url, 4<<20, false)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// download copie l'archive dans w et renvoie sa taille et son SHA-256.
func download(ctx context.Context, src Source, url string, w io.Writer) (int64, string, error) {
	resp, err := request(ctx, src, url, true)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), io.LimitReader(resp.Body, maxZip+1))
	if err != nil {
		return 0, "", fmt.Errorf("téléchargement interrompu : %w", err)
	}
	if n > maxZip {
		return 0, "", errors.New("archive uv trop grosse : téléchargement annulé")
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}

// extract copie uv.exe, uvx.exe et uvw.exe de l'archive dans dir. Les
// autres fichiers et les chemins sont ignorés : seul le nom compte.
func extract(src, dir string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("archive uv invalide : %w", err)
	}
	defer r.Close()
	found := map[string]bool{}
	for _, f := range r.File {
		name := path.Base(strings.ReplaceAll(f.Name, `\`, "/"))
		if f.FileInfo().IsDir() || !wanted(name) || found[name] {
			continue
		}
		if err := write(f, filepath.Join(dir, name)); err != nil {
			return err
		}
		found[name] = true
	}
	for _, n := range []string{"uv.exe", "uvx.exe"} {
		if !found[n] {
			return fmt.Errorf("%s absent de l'archive uv", n)
		}
	}
	return nil
}

func wanted(name string) bool {
	for _, f := range Files {
		if strings.EqualFold(f, name) {
			return true
		}
	}
	return false
}

func write(f *zip.File, dst string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, io.LimitReader(rc, maxZip))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}
