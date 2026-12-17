// Package mcptest fournit un faux serveur MCP stdio pour les tests
// (aucun usage en production).
package mcptest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// EnvVar : quand elle vaut 1, le binaire de test joue le faux serveur
// (voir MaybeServe dans TestMain).
const EnvVar = "MITSABO_FAKE_MCP"

// Tools annoncés : deux pages pour tester la pagination.
var page1 = []map[string]any{
	{"name": "Screenshot", "description": "Capture", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		"annotations": map[string]any{"readOnlyHint": true, "destructiveHint": false}},
	{"name": "Click", "description": "Clic", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"loc": map[string]any{"type": "array"}}},
		"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true}},
	{"name": "Type", "description": "Saisie", "inputSchema": map[string]any{"properties": map[string]any{}},
		"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true}},
}

var page2 = []map[string]any{
	{"name": "PowerShell", "description": "Shell", "inputSchema": map[string]any{"type": "object"},
		"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true}},
	{"name": "Process", "description": "Processus", "inputSchema": map[string]any{"type": "object"},
		"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true}},
	{"name": "Mystery", "description": "Sans annotation", "inputSchema": map[string]any{"type": "object"}},
	{"name": "Fail", "description": "Échoue", "inputSchema": map[string]any{"type": "object"},
		"annotations": map[string]any{"readOnlyHint": true}},
	{"name": "Slow", "description": "Ne répond jamais", "inputSchema": map[string]any{"type": "object"},
		"annotations": map[string]any{"readOnlyHint": true}},
	{"name": "PingCheck", "description": "Le client a-t-il répondu au ping ?", "inputSchema": map[string]any{"type": "object"},
		"annotations": map[string]any{"readOnlyHint": true}},
}

// MaybeServe joue le faux serveur et quitte si EnvVar vaut 1.
func MaybeServe() {
	if os.Getenv(EnvVar) != "1" {
		return
	}
	Serve(os.Stdin, os.Stdout)
	os.Exit(0)
}

// Serve répond aux requêtes MCP jusqu'à la fin de r.
func Serve(r io.Reader, w io.Writer) {
	br := bufio.NewReaderSize(r, 1<<20)
	enc := json.NewEncoder(w)
	pinged := false
	fmt.Fprintln(w, "journal parasite sur stdout")
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			var m struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
				Params struct {
					Name      string         `json:"name"`
					Cursor    string         `json:"cursor"`
					Arguments map[string]any `json:"arguments"`
				} `json:"params"`
				Result json.RawMessage `json:"result"`
			}
			if json.Unmarshal(line, &m) == nil {
				reply := func(res any) {
					enc.Encode(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": res})
				}
				switch {
				case m.Method == "" && string(m.ID) == `"srv-ping"`:
					pinged = m.Result != nil
				case m.Method == "initialize":
					// Requête du serveur vers le client avant la réponse.
					enc.Encode(map[string]any{"jsonrpc": "2.0", "id": "srv-ping", "method": "ping"})
					enc.Encode(map[string]any{"jsonrpc": "2.0", "method": "notifications/message", "params": map[string]any{"level": "info"}})
					reply(map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{"tools": map[string]any{}},
						"serverInfo": map[string]any{"name": "faux-windows-mcp", "version": "9.9"}})
				case m.Method == "tools/list" && m.Params.Cursor == "":
					reply(map[string]any{"tools": page1, "nextCursor": "p2"})
				case m.Method == "tools/list":
					reply(map[string]any{"tools": page2})
				case m.Method == "tools/call":
					switch m.Params.Name {
					case "Screenshot":
						reply(map[string]any{"content": []any{
							map[string]any{"type": "text", "text": "Écran 1920x1080"},
							map[string]any{"type": "image", "data": "iVBORw0KGgo=", "mimeType": "image/png"},
						}})
					case "Fail":
						reply(map[string]any{"content": []any{map[string]any{"type": "text", "text": "accès refusé"}}, "isError": true})
					case "Slow":
						// pas de réponse
					case "PingCheck":
						reply(map[string]any{"content": []any{map[string]any{"type": "text", "text": fmt.Sprint(pinged)}}})
					default:
						b, _ := json.Marshal(m.Params.Arguments)
						reply(map[string]any{"content": []any{map[string]any{"type": "text", "text": m.Params.Name + " " + string(b)}}})
					}
				case len(m.ID) > 0 && m.Method != "":
					enc.Encode(map[string]any{"jsonrpc": "2.0", "id": m.ID, "error": map[string]any{"code": -32601, "message": "inconnu"}})
				}
			}
		}
		if err != nil {
			return
		}
	}
}
