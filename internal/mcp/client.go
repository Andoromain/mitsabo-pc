// Package mcp est un client MCP (Model Context Protocol) minimal, sans
// dépendance externe : il lance un serveur local en sous-processus et lui
// parle en JSON-RPC 2.0 sur stdin/stdout (transport « stdio », un message
// JSON par ligne). Seul ce dont Mitsabo PC a besoin est couvert :
// initialize, tools/list et tools/call.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

// ProtocolVersion est la version du protocole MCP demandée au serveur.
const ProtocolVersion = "2025-06-18"

// Tool est un outil annoncé par le serveur (tools/list).
type Tool struct {
	Name        string         `json:"name"`
	Title       string         `json:"title,omitempty"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations *Annotations   `json:"annotations,omitempty"`
}

// Annotations : indications du serveur sur l'effet d'un outil. Ce sont des
// indications, pas des garanties : un outil sans annotation est traité
// comme risqué.
type Annotations struct {
	Title           string `json:"title,omitempty"`
	ReadOnlyHint    *bool  `json:"readOnlyHint,omitempty"`
	DestructiveHint *bool  `json:"destructiveHint,omitempty"`
}

// ReadOnly indique si le serveur déclare l'outil en lecture seule.
func (t Tool) ReadOnly() bool {
	return t.Annotations != nil && t.Annotations.ReadOnlyHint != nil && *t.Annotations.ReadOnlyHint
}

// Content est un bloc de résultat (texte ou image).
type Content struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"` // image : base64
	MimeType string `json:"mimeType,omitempty"`
}

// Result est le résultat d'un tools/call.
type Result struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError"`
}

// Options de lancement du serveur.
type Options struct {
	Command string
	Args    []string
	Env     []string  // ajoutées à l'environnement courant
	Dir     string    // dossier de travail
	Stderr  io.Writer // journal du serveur (nil : ignoré)
	Name    string    // nom du client annoncé au serveur
	Version string
}

// Client est une connexion à un serveur MCP local.
type Client struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	wmu    sync.Mutex
	mu     sync.Mutex
	nextID int64
	wait   map[string]chan rpcResponse
	done   chan struct{}
	err    error // cause de l'arrêt (lecture)

	// ServerName et ServerVersion viennent de la réponse à initialize.
	ServerName, ServerVersion string
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string { return fmt.Sprintf("erreur MCP %d : %s", e.Code, e.Message) }

type rpcResponse struct {
	Result json.RawMessage
	Error  *rpcError
}

type incoming struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *rpcError       `json:"error,omitempty"`
}

// ErrClosed : le serveur s'est arrêté.
var ErrClosed = errors.New("serveur MCP arrêté")

// Start lance le serveur et fait la poignée de main initialize. ctx borne
// la durée du démarrage (le premier lancement de uvx peut télécharger des
// dépendances : prévoir large).
func Start(ctx context.Context, o Options) (*Client, error) {
	cmd := exec.Command(o.Command, o.Args...)
	cmd.Env = append(os.Environ(), o.Env...)
	cmd.Dir = o.Dir
	cmd.Stderr = o.Stderr
	hideWindow(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c := &Client{cmd: cmd, stdin: stdin, wait: map[string]chan rpcResponse{}, done: make(chan struct{})}
	go c.readLoop(stdout)

	name, ver := o.Name, o.Version
	if name == "" {
		name = "mitsabo-pc"
	}
	if ver == "" {
		ver = "0"
	}
	var init struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	err = c.call(ctx, "initialize", map[string]any{
		"protocolVersion": ProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": name, "version": ver},
	}, &init)
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("initialisation : %w", err)
	}
	c.ServerName, c.ServerVersion = init.ServerInfo.Name, init.ServerInfo.Version
	if err := c.notify("notifications/initialized", nil); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// ListTools renvoie tous les outils du serveur (pages suivies).
func (c *Client) ListTools(ctx context.Context) ([]Tool, error) {
	var all []Tool
	cursor := ""
	for i := 0; i < 50; i++ {
		var params map[string]any
		if cursor != "" {
			params = map[string]any{"cursor": cursor}
		}
		var page struct {
			Tools      []Tool `json:"tools"`
			NextCursor string `json:"nextCursor"`
		}
		if err := c.call(ctx, "tools/list", params, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Tools...)
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	return all, nil
}

// CallTool appelle un outil. Une erreur de l'outil lui-même est renvoyée
// dans Result.IsError ; err ne concerne que le transport.
func (c *Client) CallTool(ctx context.Context, name string, args map[string]any) (*Result, error) {
	if args == nil {
		args = map[string]any{}
	}
	var r Result
	if err := c.call(ctx, "tools/call", map[string]any{"name": name, "arguments": args}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Close ferme stdin (le serveur s'arrête de lui-même) puis, faute d'arrêt
// rapide, termine le processus et ses enfants.
func (c *Client) Close() error {
	c.stdin.Close()
	exited := make(chan struct{})
	go func() { c.cmd.Wait(); close(exited) }()
	select {
	case <-exited:
	case <-time.After(3 * time.Second):
		killTree(c.cmd)
		select {
		case <-exited:
		case <-time.After(3 * time.Second):
		}
	}
	return nil
}

// Done est fermé quand le serveur s'arrête.
func (c *Client) Done() <-chan struct{} { return c.done }

func (c *Client) send(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	select {
	case <-c.done:
		return c.closedErr()
	default:
	}
	_, err = c.stdin.Write(append(b, '\n'))
	return err
}

func (c *Client) notify(method string, params any) error {
	m := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		m["params"] = params
	}
	return c.send(m)
}

func (c *Client) call(ctx context.Context, method string, params any, out any) error {
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	ch := make(chan rpcResponse, 1)
	c.wait[strconv.FormatInt(id, 10)] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.wait, strconv.FormatInt(id, 10))
		c.mu.Unlock()
	}()

	m := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
	if params != nil {
		m["params"] = params
	}
	if err := c.send(m); err != nil {
		return err
	}
	select {
	case r := <-ch:
		if r.Error != nil {
			return r.Error
		}
		if out != nil && len(r.Result) > 0 {
			return json.Unmarshal(r.Result, out)
		}
		return nil
	case <-ctx.Done():
		_ = c.notify("notifications/cancelled", map[string]any{"requestId": id, "reason": "annulé par Mitsabo PC"})
		return ctx.Err()
	case <-c.done:
		return c.closedErr()
	}
}

func (c *Client) closedErr() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil && !errors.Is(c.err, io.EOF) {
		return fmt.Errorf("%w : %v", ErrClosed, c.err)
	}
	return ErrClosed
}

// readLoop lit une ligne JSON à la fois. Les captures d'écran font des
// lignes de plusieurs Mo : pas de bufio.Scanner (limite de taille).
func (c *Client) readLoop(r io.Reader) {
	br := bufio.NewReaderSize(r, 1<<20)
	var err error
	for {
		var line []byte
		line, err = br.ReadBytes('\n')
		line = bytes.TrimSpace(line)
		if len(line) > 0 {
			c.handle(line)
		}
		if err != nil {
			break
		}
	}
	c.mu.Lock()
	c.err = err
	c.mu.Unlock()
	close(c.done)
}

func (c *Client) handle(line []byte) {
	var m incoming
	if json.Unmarshal(line, &m) != nil {
		return // ligne parasite (journal écrit sur stdout) : ignorée
	}
	switch {
	case m.Method != "" && len(m.ID) > 0:
		// Requête du serveur vers le client : seul ping est pris en charge.
		if m.Method == "ping" {
			_ = c.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": map[string]any{}})
			return
		}
		_ = c.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "error": rpcError{Code: -32601, Message: "méthode non prise en charge : " + m.Method}})
	case m.Method != "":
		// Notification du serveur (journal, progression) : ignorée.
	case len(m.ID) > 0:
		key := string(bytes.Trim(m.ID, `"`))
		c.mu.Lock()
		ch := c.wait[key]
		c.mu.Unlock()
		if ch != nil {
			ch <- rpcResponse{Result: m.Result, Error: m.Error}
		}
	}
}
