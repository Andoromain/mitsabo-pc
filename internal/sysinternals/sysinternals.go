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
	"strconv"
	"strings"
	"time"
)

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
	// DownloadMB : taille de l'archive téléchargée (installation seulement).
	DownloadMB int64 `json:"download_mb,omitempty"`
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

// Essentials : archives individuelles des outils utilisés par Mitsabo
// (≈ 250 Mo au lieu de ≈ 360 Mo pour la suite complète).
var Essentials = []string{"Autoruns", "Sigcheck", "Handle", "ProcessExplorer", "ProcessMonitor", "TCPView", "RAMMap", "DiskMon", "ZoomIt",
	"ListDlls", "Procdump", "Coreinfo", "Streams", "PendMoves", "PSTools"}

// FilesURL : dossier officiel des archives Sysinternals.
const FilesURL = "https://download.sysinternals.com/files/"

// Install télécharge les outils et les extrait sur la clé. full : suite
// complète (SysinternalsSuite.zip) ; sinon les outils essentiels. baseURL vide : site
// officiel (paramètre utilisé par les tests).
func Install(ctx context.Context, base, baseURL string, full bool) (Status, []string, error) {
	if baseURL == "" {
		baseURL = FilesURL
	}
	dir := Dir(base)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Status{}, nil, err
	}
	names := Essentials
	if full {
		names = []string{"SysinternalsSuite"}
	}
	var total int64
	var failed []string
	for _, n := range names {
		sz, err := fetch(ctx, baseURL+n+".zip", dir)
		if err != nil {
			failed = append(failed, n+" : "+err.Error())
			continue
		}
		total += sz
	}
	if len(failed) == len(names) {
		return Status{}, failed, fmt.Errorf("téléchargement impossible : %s", failed[0])
	}
	st := GetStatus(base)
	st.DownloadMB = total >> 20
	return st, failed, nil
}

// fetch télécharge une archive dans dir puis l'extrait.
func fetch(ctx context.Context, url, dir string) (int64, error) {
	tmp, err := os.CreateTemp(dir, "dl-*.zip")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name())
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("User-Agent", "MitsaboPC")
	resp, err := (&http.Client{Timeout: 15 * time.Minute, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}).Do(req)
	if err != nil {
		tmp.Close()
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		tmp.Close()
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	n, err := io.Copy(tmp, resp.Body)
	tmp.Close()
	if err != nil {
		return 0, fmt.Errorf("téléchargement interrompu : %w", err)
	}
	if err := unzip(tmp.Name(), dir); err != nil {
		return 0, err
	}
	return n, nil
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
		// Versions ARM64 (…64a.exe) inutiles sur un PC x64 : place gagnée sur la clé.
		if f.FileInfo().IsDir() || name == "." || strings.Contains(f.Name, "..") || filepath.IsAbs(f.Name) || reARM.MatchString(name) {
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
	Orphan      bool     `json:"orphan,omitempty"`
	// Risk : "élevé" (non signé lancé depuis un dossier modifiable par
	// l'utilisateur), "faible" (non signé ailleurs), vide sinon.
	Risk string `json:"risk,omitempty"`
	VT   *VT    `json:"vt,omitempty"`
}

// Dossiers modifiables sans droits administrateur : un exécutable non signé
// lancé au démarrage depuis l'un d'eux est typique d'un logiciel malveillant.
var reRiskyPath = regexp.MustCompile(`(?i)\\(AppData|Temp|Users\\Public)\\|\\ProgramData\\[^\\]+\.(exe|dll|bat|cmd|vbs|js|ps1)$`)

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
		e.Verified = strings.HasPrefix(strings.ToLower(e.Signer), "(verified)")
		e.VT = ParseVT(get(row, "VT detection"), get(row, "VT permalink"))
		e.Signer = stripVerified(e.Signer)
		e.Company = stripVerified(e.Company)
		if strings.Contains(strings.ToLower(e.ImagePath), "file not found") {
			// Entrée orpheline : sans danger. Les Known DLLs absentes
			// (WoW64, émulation ARM) sont normales sur beaucoup de PC.
			if e.Category == "Known DLLs" {
				continue
			}
			e.Orphan = true
			list = append(list, e)
			continue
		}
		risky := reRiskyPath.MatchString(e.ImagePath) || reRiskyPath.MatchString(e.Launch)
		if !e.Verified {
			e.Suspicious = append(e.Suspicious, "signature non vérifiée")
			e.Risk = "faible"
			if risky {
				e.Risk = "élevé"
			}
		}
		if risky && !e.Verified {
			e.Suspicious = append(e.Suspicious, "dossier utilisateur ou temporaire")
		}
		if e.VT != nil && e.VT.Positives > 0 {
			e.Suspicious = append(e.Suspicious, fmt.Sprintf("VirusTotal : %d/%d antivirus le détectent", e.VT.Positives, e.VT.Total))
			if e.VT.Positives >= 3 || e.Risk != "" {
				e.Risk = "élevé"
			} else if e.Risk == "" {
				e.Risk = "faible"
			}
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
		// Sigcheck écrit aussi des messages (« No matching files were found. »).
		if p := get(row, "Path"); strings.Contains(p, `:\`) || strings.HasPrefix(p, `\\`) {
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
	"procexp":    "Process Explorer : processus, DLL et handles en détail, vérification VirusTotal",
	"procmon":    "Process Monitor : toute l'activité fichiers, registre et processus en temps réel",
	"tcpview":    "TCPView : connexions réseau en temps réel par programme",
	"autoruns":   "Autoruns : tout ce qui démarre avec Windows (services, pilotes, tâches, extensions)",
	"rammap":     "RAMMap : utilisation détaillée de la mémoire vive",
	"diskmon":    "DiskMon : activité du disque en temps réel",
	"ZoomIt":     "ZoomIt : zoom et annotation de l'écran pour expliquer au client",
	"vmmap":      "VMMap : mémoire d'un processus en détail (fuites mémoire)",
	"DiskView":   "DiskView : carte graphique de l'occupation du disque",
	"disk2vhd":   "Disk2vhd : image VHDX d'un disque avant une intervention risquée",
	"AccessEnum": "AccessEnum : qui a accès à quels dossiers et clés de registre",
	"ShareEnum":  "ShareEnum : partages réseau et leurs permissions",
	"Winobj":     "WinObj : objets internes de Windows (usage avancé)",
	"LoadOrd":    "LoadOrder : ordre de chargement des pilotes et services",
	"Desktops":   "Desktops : jusqu'à quatre bureaux virtuels",
	"Bginfo":     "BgInfo : informations du PC affichées sur le fond d'écran",
}

// Essential indique si un outil graphique fait partie des outils essentiels
// (les autres demandent la suite complète).
func Essential(name string) bool {
	switch name {
	case "procexp", "procmon", "tcpview", "autoruns", "rammap", "diskmon", "ZoomIt":
		return true
	}
	return false
}

var reVerified = regexp.MustCompile(`(?i)\((not )?verified\)\s*`)

// stripVerified retire le préfixe « (Verified) » / « (Not Verified) ».
func stripVerified(s string) string {
	return strings.TrimSpace(reVerified.ReplaceAllString(strings.TrimSpace(s), ""))
}

var reARM = regexp.MustCompile(`(?i)(64a|a64)\.(exe|dll|sys)$`)

// ------------------------------------------------------------------ VirusTotal

// VT : résultat VirusTotal d'un fichier (empreinte seulement, rien n'est envoyé).
type VT struct {
	Positives int    `json:"positives"`
	Total     int    `json:"total"`
	Status    string `json:"status"` // « 3|72 », « Unknown », « Submitted »…
	Link      string `json:"link,omitempty"`
}

var reVT = regexp.MustCompile(`^(\d+)\s*\|\s*(\d+)$`)

// ParseVT décode une colonne « VT detection » (« 0|72 », « Unknown »…).
func ParseVT(detection, link string) *VT {
	detection = strings.TrimSpace(detection)
	if detection == "" {
		return nil
	}
	v := &VT{Status: detection, Link: strings.TrimSpace(link)}
	if m := reVT.FindStringSubmatch(detection); m != nil {
		v.Positives, _ = strconv.Atoi(m[1])
		v.Total, _ = strconv.Atoi(m[2])
	}
	return v
}

// SigFile : fichier analysé par sigcheck (mode complet, avec VirusTotal).
type SigFile struct {
	Path      string `json:"path"`
	Verified  string `json:"verified"`
	Publisher string `json:"publisher"`
	Company   string `json:"company"`
	Version   string `json:"version"`
	VT        *VT    `json:"vt,omitempty"`
}

// ParseSigcheckVT décode « sigcheck -c -v -vt ».
func ParseSigcheckVT(out string) ([]SigFile, error) {
	out = fromHeader(out, "Path")
	r := csv.NewReader(strings.NewReader(out))
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("sortie de Sigcheck illisible : %w", err)
	}
	list := []SigFile{}
	if len(rows) == 0 {
		return list, nil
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
	for _, row := range rows[1:] {
		p := get(row, "Path")
		if !strings.Contains(p, `:\`) && !strings.HasPrefix(p, `\\`) {
			continue
		}
		link := get(row, "VT link")
		if link == "" {
			link = get(row, "VT Link")
		}
		list = append(list, SigFile{Path: p, Verified: get(row, "Verified"), Publisher: get(row, "Publisher"), Company: get(row, "Company"),
			Version: get(row, "File version"), VT: ParseVT(get(row, "VT detection"), link)})
	}
	return list, nil
}

// ------------------------------------------------------------------ Tcpvcon

// Conn : connexion réseau (tcpvcon -a -c -n).
type Conn struct {
	Proto   string `json:"proto"`
	Process string `json:"process"`
	PID     int    `json:"pid"`
	State   string `json:"state"`
	Local   string `json:"local"`
	Remote  string `json:"remote"`
}

// ParseTcpvcon décode la sortie CSV de tcpvcon.
func ParseTcpvcon(out string) []Conn {
	r := csv.NewReader(strings.NewReader(out))
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	rows, _ := r.ReadAll()
	list := []Conn{}
	for _, f := range rows {
		if len(f) < 5 {
			continue
		}
		proto := strings.ToUpper(strings.TrimSpace(f[0]))
		if !strings.HasPrefix(proto, "TCP") && !strings.HasPrefix(proto, "UDP") {
			continue
		}
		pid, err := strconv.Atoi(strings.TrimSpace(f[2]))
		if err != nil {
			continue
		}
		c := Conn{Proto: proto, Process: strings.TrimSpace(f[1]), PID: pid, State: strings.TrimSpace(f[3]), Local: strings.TrimSpace(f[4])}
		if len(f) > 5 {
			c.Remote = strings.TrimSpace(f[5])
		}
		list = append(list, c)
	}
	return list
}

// ------------------------------------------------------------------ ListDLLs

// DLL : DLL non signée chargée dans un processus (listdlls -u).
type DLL struct {
	Process string `json:"process"`
	PID     int    `json:"pid"`
	Path    string `json:"path"`
}

var (
	reDLLProc = regexp.MustCompile(`^(\S.*?)\s+pid:\s*(\d+)\s*$`)
	reDLLLine = regexp.MustCompile(`^0x[0-9A-Fa-f]+\s+0x[0-9A-Fa-f]+\s+(.+)$`)
)

// ParseListDlls décode la sortie texte de listdlls.
func ParseListDlls(out string) []DLL {
	list := []DLL{}
	proc, pid := "", 0
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r ")
		if m := reDLLProc.FindStringSubmatch(line); m != nil {
			proc = m[1]
			pid, _ = strconv.Atoi(m[2])
			continue
		}
		if m := reDLLLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil && proc != "" {
			list = append(list, DLL{Process: proc, PID: pid, Path: strings.TrimSpace(m[1])})
		}
	}
	return list
}

// ------------------------------------------------------------------ Coreinfo

// CPUFeature : fonction du processeur (coreinfo).
type CPUFeature struct {
	Name        string `json:"name"`
	Present     bool   `json:"present"`
	Description string `json:"description"`
}

var reCore = regexp.MustCompile(`^([A-Za-z0-9_.\-]+)\s+([*-])\s+(.+)$`)

// ParseCoreinfo décode « coreinfo -v » (ou -f) : lignes « NOM  *|-  texte ».
func ParseCoreinfo(out string) (cpu string, feats []CPUFeature) {
	feats = []CPUFeature{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r ")
		if m := reCore.FindStringSubmatch(line); m != nil {
			feats = append(feats, CPUFeature{Name: m[1], Present: m[2] == "*", Description: strings.TrimSpace(m[3])})
			continue
		}
		if cpu == "" && (strings.Contains(line, "Intel(R)") || strings.Contains(line, "AMD ") || strings.Contains(line, "CPU @")) {
			cpu = strings.TrimSpace(line)
		}
	}
	return cpu, feats
}

// ------------------------------------------------------------------ Streams

// Stream : flux de données alternatif (ADS) attaché à un fichier.
type Stream struct {
	File   string `json:"file"`
	Stream string `json:"stream"`
	Size   int64  `json:"size"`
}

var reStream = regexp.MustCompile(`^\s+:([^:]+):\$DATA\s+(\d+)`)

// ParseStreams décode la sortie de streams.
func ParseStreams(out string) []Stream {
	list := []Stream{}
	file := ""
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if m := reStream.FindStringSubmatch(line); m != nil && file != "" {
			n, _ := strconv.ParseInt(m[2], 10, 64)
			list = append(list, Stream{File: file, Stream: m[1], Size: n})
			continue
		}
		t := strings.TrimSpace(line)
		if strings.HasSuffix(t, ":") && (strings.Contains(t, `:\`) || strings.HasPrefix(t, `\\`)) && line == strings.TrimLeft(line, " \t") {
			file = strings.TrimSuffix(t, ":")
		}
	}
	return list
}

// ------------------------------------------------------------------ PendMoves

// PendingMove : opération de fichier programmée au prochain redémarrage.
type PendingMove struct {
	Source string `json:"source"`
	Target string `json:"target"` // « DELETE » = suppression
}

// ParsePendMoves décode la sortie de pendmoves.
func ParsePendMoves(out string) []PendingMove {
	list := []PendingMove{}
	var cur *PendingMove
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(strings.TrimRight(line, "\r"))
		switch {
		case strings.HasPrefix(t, "Source:"):
			list = append(list, PendingMove{Source: strings.TrimSpace(strings.TrimPrefix(t, "Source:"))})
			cur = &list[len(list)-1]
		case strings.HasPrefix(t, "Target:") && cur != nil:
			cur.Target = strings.TrimSpace(strings.TrimPrefix(t, "Target:"))
			cur = nil
		}
	}
	return list
}

// ------------------------------------------------------------------ PsPing

// PingStats : statistiques de psping (connexion TCP).
type PingStats struct {
	Sent     int     `json:"sent"`
	Received int     `json:"received"`
	LossPct  float64 `json:"loss_pct"`
	MinMs    float64 `json:"min_ms"`
	MaxMs    float64 `json:"max_ms"`
	AvgMs    float64 `json:"avg_ms"`
}

var (
	rePsCount = regexp.MustCompile(`Sent = (\d+), Received = (\d+), Lost = \d+ \(([\d.,]+)% loss\)`)
	rePsTime  = regexp.MustCompile(`Minimum = ([\d.,]+)ms, Maximum = ([\d.,]+)ms, Average = ([\d.,]+)ms`)
)

func atof(s string) float64 {
	f, _ := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	return f
}

// ParsePsping décode le résumé de psping. ok=false si aucun résumé.
func ParsePsping(out string) (PingStats, bool) {
	var s PingStats
	m := rePsCount.FindStringSubmatch(out)
	if m == nil {
		return s, false
	}
	s.Sent, _ = strconv.Atoi(m[1])
	s.Received, _ = strconv.Atoi(m[2])
	s.LossPct = atof(m[3])
	if t := rePsTime.FindStringSubmatch(out); t != nil {
		s.MinMs, s.MaxMs, s.AvgMs = atof(t[1]), atof(t[2]), atof(t[3])
	}
	return s, true
}
