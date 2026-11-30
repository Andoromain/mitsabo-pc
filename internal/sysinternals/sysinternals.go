// Package sysinternals installe la suite Microsoft Sysinternals sur la clé
// (téléchargée depuis le site officiel : elle n'est pas redistribuée avec
// Mitsabo PC) et décode la sortie d'Autoruns, Sigcheck et Handle.
package sysinternals

import (
	"archive/zip"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// URL officielle de la suite complète.
const SuiteURL = "https://download.sysinternals.com/files/SysinternalsSuite.zip"

// Dir : dossier d'installation sur la clé.
func Dir(base string) string { return filepath.Join(base, "tools", "sysinternals") }

// Exe renvoie le chemin d'un outil (version 64 bits si présente), ou "".
func Exe(base, name string) string {
	d := Dir(base)
	for _, n := range []string{name + "64.exe", name + ".exe"} {
		p := filepath.Join(d, n)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

// Status : état de l'installation.
type Status struct {
	Installed bool   `json:"installed"`
	Dir       string `json:"dir"`
	Files     int    `json:"files"`
	SizeMB    int64  `json:"size_mb"`
	Date      string `json:"date,omitempty"`
}

// GetStatus inspecte le dossier.
func GetStatus(base string) Status {
	s := Status{Dir: Dir(base)}
	var size int64
	var newest time.Time
	entries, _ := os.ReadDir(s.Dir)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && !e.IsDir() {
			s.Files++
			size += info.Size()
			if info.ModTime().After(newest) {
				newest = info.ModTime()
			}
		}
	}
	s.SizeMB = size >> 20
	s.Installed = Exe(base, "autorunsc") != ""
	if !newest.IsZero() {
		s.Date = newest.Format("2006-01-02")
	}
	return s
}

// Install télécharge la suite et l'extrait sur la clé. url vide : site officiel.
func Install(ctx context.Context, base, url string) (Status, error) {
	if url == "" {
		url = SuiteURL
	}
	dir := Dir(base)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Status{}, err
	}
	tmp, err := os.CreateTemp(dir, "suite-*.zip")
	if err != nil {
		return Status{}, err
	}
	defer os.Remove(tmp.Name())
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("User-Agent", "MitsaboPC")
	resp, err := (&http.Client{Timeout: 10 * time.Minute, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}).Do(req)
	if err != nil {
		tmp.Close()
		return Status{}, fmt.Errorf("téléchargement impossible : %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		tmp.Close()
		return Status{}, fmt.Errorf("téléchargement refusé (HTTP %d)", resp.StatusCode)
	}
	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		return Status{}, fmt.Errorf("téléchargement interrompu : %w", err)
	}
	tmp.Close()
	if err := unzip(tmp.Name(), dir); err != nil {
		return Status{}, err
	}
	return GetStatus(base), nil
}

func unzip(src, dst string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("archive invalide : %w", err)
	}
	defer r.Close()
	for _, f := range r.File {
		// La suite est à plat : on ignore dossiers et chemins suspects.
		name := filepath.Base(f.Name)
		if f.FileInfo().IsDir() || name == "." || strings.Contains(f.Name, "..") || filepath.IsAbs(f.Name) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(filepath.Join(dst, name))
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// fromHeader renvoie le texte à partir de la ligne d'en-tête CSV contenant
// la colonne marker (les outils affichent parfois des lignes avant).
func fromHeader(out, marker string) string {
	out = strings.TrimPrefix(out, "\uFEFF")
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	for i, l := range lines {
		if strings.Contains(l, marker) && strings.Contains(l, ",") {
			return strings.Join(lines[i:], "\n")
		}
	}
	return out
}

// ------------------------------------------------------------------ Autoruns

// AutorunEntry : élément lancé automatiquement (autorunsc -c).
type AutorunEntry struct {
	Category    string   `json:"category"`
	Location    string   `json:"location"`
	Entry       string   `json:"entry"`
	Enabled     bool     `json:"enabled"`
	Description string   `json:"description"`
	Signer      string   `json:"signer"`
	Verified    bool     `json:"verified"`
	Company     string   `json:"company"`
	ImagePath   string   `json:"image_path"`
	Launch      string   `json:"launch"`
	Suspicious  []string `json:"suspicious,omitempty"`
}

var reRiskyPath = regexp.MustCompile(`(?i)\\(AppData\\Local\\Temp|Windows\\Temp|Users\\Public)\\|\\AppData\\Roaming\\[^\\]+\.(exe|dll|bat|vbs|js|ps1)$`)

// ParseAutoruns décode la sortie CSV d'autorunsc (-c), en-tête compris.
func ParseAutoruns(out string) ([]AutorunEntry, error) {
	out = fromHeader(out, "Entry Location")
	r := csv.NewReader(strings.NewReader(out))
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("sortie d'Autoruns illisible : %w", err)
	}
	if len(rows) < 1 {
		return nil, fmt.Errorf("sortie d'Autoruns vide")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.TrimSpace(h)] = i
	}
	get := func(row []string, name string) string {
		if i, ok := col[name]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	if _, ok := col["Entry"]; !ok {
		return nil, fmt.Errorf("en-tête d'Autoruns non reconnu")
	}
	var list []AutorunEntry
	for _, row := range rows[1:] {
		e := AutorunEntry{
			Category: get(row, "Category"), Location: get(row, "Entry Location"), Entry: get(row, "Entry"),
			Enabled: strings.EqualFold(get(row, "Enabled"), "enabled"), Description: get(row, "Description"),
			Signer: get(row, "Signer"), Company: get(row, "Company"), ImagePath: get(row, "Image Path"), Launch: get(row, "Launch String"),
		}
		if e.Entry == "" {
			continue
		}
		e.Verified = strings.HasPrefix(e.Signer, "(Verified)")
		e.Signer = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(e.Signer, "(Verified)"), "(Not verified)"))
		if !e.Verified {
			e.Suspicious = append(e.Suspicious, "signature non vérifiée")
		}
		if strings.Contains(strings.ToLower(e.ImagePath), "file not found") {
			e.Suspicious = append(e.Suspicious, "fichier introuvable (entrée orpheline)")
		}
		if reRiskyPath.MatchString(e.ImagePath) || reRiskyPath.MatchString(e.Launch) {
			e.Suspicious = append(e.Suspicious, "lancé depuis un dossier temporaire ou utilisateur")
		}
		list = append(list, e)
	}
	return list, nil
}

// ------------------------------------------------------------------ Sigcheck

// UnsignedFile : fichier exécutable non signé (sigcheck -u -c).
type UnsignedFile struct {
	Path      string `json:"path"`
	Verified  string `json:"verified"`
	Date      string `json:"date"`
	Publisher string `json:"publisher"`
	Company   string `json:"company"`
	Product   string `json:"product"`
	Version   string `json:"version"`
}

// ParseSigcheck décode la sortie CSV de sigcheck (-c).
func ParseSigcheck(out string) ([]UnsignedFile, error) {
	out = fromHeader(out, "Path")
	r := csv.NewReader(strings.NewReader(out))
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("sortie de Sigcheck illisible : %w", err)
	}
	if len(rows) == 0 {
		return []UnsignedFile{}, nil
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.TrimSpace(h)] = i
	}
	get := func(row []string, name string) string {
		if i, ok := col[name]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	out2 := []UnsignedFile{}
	for _, row := range rows[1:] {
		if p := get(row, "Path"); p != "" {
			out2 = append(out2, UnsignedFile{Path: p, Verified: get(row, "Verified"), Date: get(row, "Date"), Publisher: get(row, "Publisher"),
				Company: get(row, "Company"), Product: get(row, "Product"), Version: get(row, "File version")})
		}
	}
	return out2, nil
}

// ------------------------------------------------------------------ Handle

// Lock : processus qui garde un fichier ouvert (handle).
type Lock struct {
	Process string `json:"process"`
	PID     int    `json:"pid"`
	Type    string `json:"type"`
	Path    string `json:"path"`
}

var reHandle = regexp.MustCompile(`^(\S.*?)\s+pid:\s*(\d+)\s+type:\s*(\S+)\s+(?:\([^)]*\)\s+)?[0-9A-Fa-f]+:\s+(.+)$`)

// ParseHandle décode la sortie de handle.exe.
func ParseHandle(out string) []Lock {
	locks := []Lock{}
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		m := reHandle.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		var pid int
		fmt.Sscan(m[2], &pid)
		locks = append(locks, Lock{Process: strings.TrimSpace(m[1]), PID: pid, Type: m[3], Path: strings.TrimSpace(m[4])})
	}
	return locks
}

// GUITools : outils graphiques que l'interface peut ouvrir.
var GUITools = map[string]string{
	"procexp":  "Process Explorer : processus, DLL et handles en détail, vérification VirusTotal",
	"procmon":  "Process Monitor : toute l'activité fichiers, registre et processus en temps réel",
	"tcpview":  "TCPView : connexions réseau en temps réel par programme",
	"autoruns": "Autoruns : tout ce qui démarre avec Windows (services, pilotes, tâches, extensions)",
	"rammap":   "RAMMap : utilisation détaillée de la mémoire vive",
	"diskmon":  "DiskMon : activité du disque en temps réel",
	"ZoomIt":   "ZoomIt : zoom et annotation de l'écran pour expliquer au client",
}
