// Package winmcp branche le serveur MCP Windows-MCP
// (https://github.com/CursorTouch/Windows-MCP, licence MIT) sur l'agent :
// Mitsabo PC le lance en local (uvx windows-mcp serve, transport stdio),
// lit ses outils et les expose au modèle sous le préfixe « win_ ».
//
// Le connecteur MCP de l'API Claude n'accepte que des serveurs distants :
// ici c'est Mitsabo qui joue le rôle de client MCP, sur le PC du client.
package winmcp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/config"
	"github.com/Andoromain/mitsabo-pc/internal/mcp"
	"github.com/Andoromain/mitsabo-pc/internal/session"
	"github.com/Andoromain/mitsabo-pc/internal/tools"
	"github.com/Andoromain/mitsabo-pc/internal/uvportable"
)

// DefaultVersion : version de windows-mcp lancée par défaut (épinglée pour
// que le cache uv de la clé reste valable d'une intervention à l'autre).
const DefaultVersion = "0.9.1"

// Prefix est ajouté au nom des outils de Windows-MCP.
const Prefix = "win_"

// Sensibles : outils qui touchent au système. Accord à chaque appel.
var Sensibles = []string{"PowerShell", "Registry", "FileSystem", "Process"}

// noRestore : actions sensibles qui ne modifient pas la configuration du
// système (pas de point de restauration automatique avant).
var noRestore = []string{"Process"}

// ErrNotFound : uvx introuvable (ni sur la clé, ni dans le PATH).
var ErrNotFound = errors.New("uvx introuvable sur la clé et dans le PATH")

// goos et installUV sont remplacés par les tests.
var (
	goos      = runtime.GOOS
	installUV = func(ctx context.Context, baseDir string) error {
		_, err := uvportable.Install(ctx, baseDir, uvportable.Source{})
		return err
	}
)

// Server est une instance de Windows-MCP en cours d'exécution.
type Server struct {
	Client *mcp.Client
	Tools  []*tools.Tool
	log    *os.File
}

// Close arrête le serveur.
func (s *Server) Close() {
	if s == nil {
		return
	}
	s.Client.Close()
	if s.log != nil {
		s.log.Close()
	}
}

// UVDir : dossier d'uv portable sur la clé (exécutable, cache, Python).
func UVDir(baseDir string) string { return filepath.Join(baseDir, "tools", "uv") }

// Command trouve l'exécutable à lancer.
func Command(baseDir string, w config.WindowsMCP) (string, error) {
	if w.Command != "" {
		cmd := w.Command
		if !filepath.IsAbs(cmd) && strings.ContainsAny(cmd, `/\`) {
			cmd = filepath.Join(baseDir, cmd)
		}
		return exec.LookPath(cmd)
	}
	exe := "uvx"
	if goos == "windows" {
		exe = "uvx.exe"
	}
	if p := filepath.Join(UVDir(baseDir), exe); fileExists(p) {
		return p, nil
	}
	if p, err := exec.LookPath("uvx"); err == nil {
		return p, nil
	}
	return "", ErrNotFound
}

// Args renvoie les arguments de lancement.
func Args(w config.WindowsMCP) []string {
	if len(w.Args) > 0 {
		return w.Args
	}
	v := w.Version
	if v == "" {
		v = DefaultVersion
	}
	pkg := "windows-mcp"
	if v != "latest" {
		pkg += "==" + v
	}
	return []string{pkg, "serve"}
}

// Env renvoie les variables d'environnement du serveur : télémétrie coupée,
// cache uv et Python sur la clé (portable d'un PC à l'autre), images à la
// taille que l'API Claude garde telle quelle.
func Env(baseDir string, w config.WindowsMCP) []string {
	uv := UVDir(baseDir)
	env := map[string]string{
		"ANONYMIZED_TELEMETRY":  "false",
		"POSTHOG_API_KEY":       "",
		"UV_CACHE_DIR":          filepath.Join(uv, "cache"),
		"UV_PYTHON_INSTALL_DIR": filepath.Join(uv, "python"),
		"UV_TOOL_DIR":           filepath.Join(uv, "tools"),
		"UV_LINK_MODE":          "copy", // clé USB en exFAT/FAT32 : pas de liens
		"UV_PYTHON_PREFERENCE":  "only-managed",
		"UV_NO_PROGRESS":        "1",
		// L'API Claude réduit les images de plus de 1568 px de côté ; au-delà
		// les coordonnées lues par le modèle ne correspondraient plus à l'écran.
		"WINDOWS_MCP_MAX_IMAGE_SIZE": "1560x1560",
		"WINDOWS_MCP_LANGUAGE":       "en",
	}
	if w.Offline {
		env["UV_OFFLINE"] = "1"
	}
	if len(w.ExcludeTools) > 0 {
		env["WINDOWS_MCP_EXCLUDE_TOOLS"] = strings.Join(w.ExcludeTools, ",")
	}
	for k, v := range w.Env {
		env[k] = v
	}
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]string, 0, len(env))
	for _, k := range keys {
		out = append(out, k+"="+env[k])
	}
	return out
}

// Start lance Windows-MCP et prépare ses outils. info reçoit les messages
// de progression (peut être nil).
func Start(ctx context.Context, baseDir, version string, w config.WindowsMCP, info func(string)) (*Server, error) {
	if !w.On() {
		return nil, errors.New("Windows-MCP désactivé dans config.json")
	}
	if goos != "windows" && w.Command == "" {
		return nil, errors.New("Windows-MCP ne fonctionne que sous Windows")
	}
	cmd, err := Command(baseDir, w)
	if errors.Is(err, ErrNotFound) && w.Command == "" && !w.Offline {
		// uv n'est pas redistribué : téléchargé depuis sa release officielle, empreinte vérifiée.
		if info != nil {
			info("uv absent de la clé : téléchargement d'uv " + uvportable.Version + " depuis GitHub (≈ 20 Mo, empreinte vérifiée)…")
		}
		ictx, icancel := context.WithTimeout(ctx, 10*time.Minute)
		ierr := installUV(ictx, baseDir)
		icancel()
		if ierr != nil {
			return nil, fmt.Errorf("téléchargement d'uv impossible : %w (sinon, copier uv.exe et uvx.exe dans tools\\uv\\ sur la clé)", ierr)
		}
		cmd, err = Command(baseDir, w)
	}
	if err != nil {
		if errors.Is(err, ErrNotFound) && w.Offline {
			err = fmt.Errorf("%w : mode hors ligne, copier uv.exe et uvx.exe dans tools\\uv\\ sur la clé", err)
		}
		return nil, err
	}
	timeout := time.Duration(w.StartTimeoutS) * time.Second
	if timeout <= 0 {
		timeout = 240 * time.Second
	}
	if info != nil {
		info("Démarrage de Windows-MCP (le premier lancement télécharge Python et ses dépendances sur la clé)…")
	}
	var logf *os.File
	if dir := filepath.Join(baseDir, "logs"); os.MkdirAll(dir, 0o755) == nil {
		logf, _ = os.OpenFile(filepath.Join(dir, "windows-mcp_"+time.Now().Format("2006-01-02")+".log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	}
	sctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	opts := mcp.Options{Command: cmd, Args: Args(w), Env: Env(baseDir, w), Dir: baseDir, Name: "mitsabo-pc", Version: version}
	if logf != nil {
		opts.Stderr = logf
	}
	c, err := mcp.Start(sctx, opts)
	if err != nil {
		if logf != nil {
			logf.Close()
		}
		if errors.Is(err, context.DeadlineExceeded) {
			err = fmt.Errorf("pas de réponse après %s (voir logs\\windows-mcp_*.log)", timeout)
		}
		return nil, err
	}
	list, err := c.ListTools(sctx)
	if err != nil {
		c.Close()
		if logf != nil {
			logf.Close()
		}
		return nil, fmt.Errorf("liste des outils : %w", err)
	}
	return &Server{Client: c, Tools: Wrap(c, list, w), log: logf}, nil
}

// Attach lance Windows-MCP et ajoute ses outils à la session. Sans
// Windows-MCP (désactivé, absent, en échec), Mitsabo continue avec ses
// outils intégrés : renvoie nil et prévient par info.
func Attach(ctx context.Context, s *session.Session, baseDir, version string, w config.WindowsMCP, info func(string)) *Server {
	if !w.On() || (goos != "windows" && w.Command == "") {
		return nil
	}
	srv, err := Start(ctx, baseDir, version, w, info)
	if err != nil {
		if info != nil {
			info("Windows-MCP indisponible, l'agent continue avec ses outils intégrés : " + err.Error())
		}
		return nil
	}
	s.AddTools(srv.Tools...)
	if info != nil {
		v := srv.Client.ServerVersion
		if v != "" {
			v = " " + v
		}
		info(fmt.Sprintf("Windows-MCP%s prêt : %d outils (écran, souris, clavier, fenêtres).", v, len(srv.Tools)))
	}
	return srv
}

// Detach arrête le serveur et retire ses outils de la session.
func (s *Server) Detach(sess *session.Session) {
	if s == nil {
		return
	}
	sess.RemoveTools()
	s.Close()
}

// caller est la partie du client MCP utilisée par les outils (remplaçable en test).
type caller interface {
	CallTool(ctx context.Context, name string, args map[string]any) (*mcp.Result, error)
}

// Wrap transforme les outils MCP en outils Mitsabo :
//   - lecture seule déclarée par le serveur (Screenshot, Snapshot…) : lecture, sans accord ;
//   - PowerShell, Registry, FileSystem, Process, et tout outil sans annotation :
//     action, accord à chaque appel, point de restauration avant (sauf Process) ;
//   - le reste (Click, Type, App, Shortcut…) : pilotage, un seul accord par
//     intervention (ou à chaque appel si confirm_each_ui).
func Wrap(c caller, list []mcp.Tool, w config.WindowsMCP) []*tools.Tool {
	var out []*tools.Tool
	for _, mt := range list {
		if slices.Contains(w.ExcludeTools, mt.Name) || mt.Name == "" {
			continue
		}
		name := mt.Name
		kind := tools.Action
		label := "Windows-MCP : " + name
		desc := "[Windows-MCP] " + strings.TrimSpace(mt.Description)
		sensitive := slices.Contains(Sensibles, name) || mt.Annotations == nil
		if mt.ReadOnly() {
			kind = tools.Read
		}
		schema := mt.InputSchema
		if schema == nil {
			schema = map[string]any{}
		}
		if _, ok := schema["type"]; !ok {
			schema["type"] = "object"
		}
		timeout := 2 * time.Minute
		if name == "PowerShell" {
			timeout = 10 * time.Minute
		}
		t := tools.External(Prefix+name, label, desc, kind, schema, timeout,
			func(ctx context.Context, in map[string]any) (string, []tools.Image, error) {
				return call(ctx, c, name, in, timeout)
			})
		if kind == tools.Action {
			switch {
			case sensitive:
				t.NoRestore = slices.Contains(noRestore, name)
			default:
				t.NoRestore = true
				if !w.ConfirmEachUI {
					t.Group = tools.GroupPilotage
				}
			}
		}
		out = append(out, t)
	}
	return out
}

func call(ctx context.Context, c caller, name string, in map[string]any, timeout time.Duration) (string, []tools.Image, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	r, err := c.CallTool(ctx, name, in)
	if err != nil {
		if errors.Is(err, mcp.ErrClosed) {
			return "", nil, errors.New("Windows-MCP s'est arrêté (voir logs\\windows-mcp_*.log)")
		}
		return "", nil, err
	}
	var sb strings.Builder
	var imgs []tools.Image
	for _, b := range r.Content {
		switch b.Type {
		case "text":
			if sb.Len() > 0 {
				sb.WriteString("\n")
			}
			sb.WriteString(b.Text)
		case "image":
			if b.Data != "" {
				mt := b.MimeType
				if mt == "" {
					mt = "image/png"
				}
				imgs = append(imgs, tools.Image{MediaType: mt, Data: b.Data})
			}
		default:
			if sb.Len() > 0 {
				sb.WriteString("\n")
			}
			sb.WriteString("[contenu " + b.Type + " non pris en charge]")
		}
	}
	out := sb.String()
	if len(imgs) > 0 {
		if out != "" {
			out += "\n"
		}
		out += fmt.Sprintf("[%d capture(s) d'écran jointe(s)]", len(imgs))
	}
	if r.IsError {
		return out, imgs, errors.New("Windows-MCP a signalé une erreur")
	}
	return out, imgs, nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
