package tools

import (
	"context"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/uvportable"
)

func init() {
	register(&Tool{Name: "get_uv_status", Label: "uv (Windows-MCP) : état", Kind: Read,
		Description: "Indique si uv, qui sert à lancer Windows-MCP (voir et piloter l'écran), est installé sur la clé dans tools\\uv, et en quelle version.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			return jsonOf(uvportable.GetStatus(usbBase())), nil
		}})
	register(&Tool{Name: "uv_install", Label: "Installer uv sur la clé (Windows-MCP)", Kind: Action, Timeout: 10 * time.Minute, NoRestore: true,
		Description: "Télécharge uv " + uvportable.Version + " depuis sa release officielle sur GitHub (astral-sh/uv, ≈ 20 Mo), vérifie son empreinte SHA-256 et l'installe sur la clé dans tools\\uv. uv sert à lancer Windows-MCP. Ne modifie pas le PC. L'agent le fait aussi tout seul au premier lancement de Windows-MCP.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			st, err := uvportable.Install(ctx, usbBase(), uvportable.Source{})
			if err != nil {
				return result(false, "", err), nil
			}
			return jsonOf(map[string]any{"ok": true, "status": st}), nil
		}})
}
