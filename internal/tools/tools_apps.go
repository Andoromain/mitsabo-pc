package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/ps"
)

// App : logiciel installable depuis le site officiel de son éditeur.
// L'installeur est conservé sur la clé (tools\installers) pour les PC
// suivants, et sa signature numérique est vérifiée avant chaque usage.
type App struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	File   string   `json:"file"`
	Kind   string   `json:"kind"`   // msi ou exe
	Args   []string `json:"args"`   // arguments d'installation silencieuse (exe)
	Signer string   `json:"signer"` // expression attendue dans le sujet du certificat
	Detect string   `json:"detect"` // expression sur le nom affiché dans « Programmes »
	Appx   string   `json:"appx"`   // ou nom du paquet MSIX (Teams)
	Note   string   `json:"note,omitempty"`
}

// Apps : catalogue, dans l'ordre d'affichage.
var Apps = []App{
	{ID: "chrome", Name: "Google Chrome", Kind: "msi",
		URL:  "https://dl.google.com/dl/chrome/install/googlechromestandaloneenterprise64.msi",
		File: "GoogleChromeEnterprise64.msi", Signer: `CN="?Google LLC`, Detect: `^Google Chrome$`},
	{ID: "firefox", Name: "Mozilla Firefox", Kind: "exe",
		URL:  "https://download.mozilla.org/?product=firefox-latest-ssl&os=win64&lang=fr",
		File: "FirefoxSetup-fr.exe", Args: []string{"/S", "/PreventRebootRequired=true"},
		Signer: `CN="?Mozilla Corporation`, Detect: `^Mozilla Firefox`},
	{ID: "opera", Name: "Opera", Kind: "exe",
		URL:  "https://net.geo.opera.com/opera/stable/windows",
		File: "OperaSetup.exe", Args: []string{"--silent", "--allusers=1", "--launchopera=0", "--setdefaultbrowser=0", "--desktopshortcut=1"},
		Signer: `CN="?Opera Norway AS`, Detect: `^Opera( Stable)?\b`,
		Note: "Installeur en ligne : Opera télécharge le reste pendant l'installation."},
	{ID: "teams", Name: "Microsoft Teams", Kind: "exe",
		URL:  "https://go.microsoft.com/fwlink/?linkid=2243204&clcid=0x409",
		File: "teamsbootstrapper.exe", Args: []string{"-p"},
		Signer: `CN="?Microsoft Corporation`, Appx: "MSTeams",
		Note: "Nouveau Teams, installé pour tous les utilisateurs ; le programme d'installation télécharge Teams pendant l'installation."},
	{ID: "citrix", Name: "Citrix Workspace", Kind: "exe",
		URL:  "https://downloadplugins.citrix.com/Windows/CitrixWorkspaceApp.exe",
		File: "CitrixWorkspaceApp.exe", Args: []string{"/silent", "/noreboot", "/AutoUpdateCheck=auto"},
		Signer: `CN="?(Citrix|Cloud Software Group)`, Detect: `^Citrix Workspace`,
		Note: "L'installation vaut acceptation de la licence Citrix pour le client."},
}

func appByID(id string) (App, bool) {
	for _, a := range Apps {
		if a.ID == id {
			return a, true
		}
	}
	return App{}, false
}

func appIDs() []string {
	ids := make([]string, len(Apps))
	for i, a := range Apps {
		ids[i] = a.ID
	}
	return ids
}

func installersDir() string { return filepath.Join(usbBase(), "tools", "installers") }

func appsList() string {
	var b []string
	for _, a := range Apps {
		b = append(b, a.ID+" ("+a.Name+")")
	}
	return strings.Join(b, ", ")
}

func validateApps(in map[string]any) error {
	arr, ok := in["apps"].([]any)
	if !ok || len(arr) == 0 {
		return fmt.Errorf("apps doit être une liste non vide parmi : %s", strings.Join(appIDs(), ", "))
	}
	for _, v := range arr {
		s, _ := v.(string)
		if _, ok := appByID(s); !ok {
			return fmt.Errorf("logiciel inconnu : %v", v)
		}
	}
	return nil
}

// runApps lance install_app.ps1 pour chaque logiciel demandé, l'un après l'autre.
func runApps(ctx context.Context, in map[string]any, downloadOnly bool) (string, error) {
	body, err := scripts.ReadFile("scripts/install_app.ps1")
	if err != nil {
		return "", err
	}
	useCache := true
	if v, ok := in["use_cache"].(bool); ok {
		useCache = v
	}
	var results []json.RawMessage
	ok := 0
	for _, v := range in["apps"].([]any) {
		a, _ := appByID(v.(string))
		if ctx.Err() != nil {
			break
		}
		out, err := ps.RunScript(ctx, string(body), map[string]any{"app": a, "cache_dir": installersDir(), "use_cache": useCache,
			"force": boolIn(in, "force"), "download_only": downloadOnly}, 25*time.Minute)
		if err != nil || !json.Valid([]byte(out)) {
			msg := ps.Tail(out, 3)
			if err != nil {
				msg = err.Error() + " " + msg
			}
			out = jsonOf(map[string]any{"id": a.ID, "name": a.Name, "status": "échec", "error": strings.TrimSpace(msg)})
		} else if !strings.Contains(out, `"échec"`) {
			ok++
		}
		results = append(results, json.RawMessage(out))
	}
	return jsonOf(map[string]any{"ok": ok == len(results), "succeeded": ok, "results": results, "cache_dir": installersDir()}), nil
}

func init() {
	appsSchema := map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": appIDs()}, "description": "Logiciels : " + appsList()}
	register(&Tool{Name: "get_apps_status", Label: "Logiciels courants : état", Kind: Read,
		Description: "Pour chaque logiciel du catalogue d'installation (" + appsList() + ") : installé ou non, version, et installeur déjà présent sur la clé.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			body, err := scripts.ReadFile("scripts/apps_status.ps1")
			if err != nil {
				return "", err
			}
			return ps.RunScript(ctx, string(body), map[string]any{"apps": Apps, "cache_dir": installersDir()}, 90*time.Second)
		}})
	register(&Tool{Name: "install_apps", Label: "Installer des logiciels", Kind: Action, Timeout: 2 * time.Hour,
		Description: "Installe en silencieux, pour tous les utilisateurs, des logiciels depuis le site officiel de l'éditeur : " + appsList() + ". L'installeur est vérifié (signature numérique de l'éditeur) et gardé sur la clé 30 jours pour les PC suivants. Un logiciel déjà installé est ignoré sauf force=true (réinstallation ou mise à jour). Internet requis sauf si l'installeur est déjà sur la clé (Teams et Opera téléchargent aussi pendant l'installation).",
		Schema: obj(map[string]any{"apps": appsSchema,
			"force":     map[string]any{"type": "boolean", "description": "Réinstaller même si déjà présent"},
			"use_cache": map[string]any{"type": "boolean", "description": "Réutiliser l'installeur de la clé s'il a moins de 30 jours (défaut : oui)"}}, "apps"),
		validate: validateApps,
		native: func(ctx context.Context, in map[string]any) (string, error) {
			return runApps(ctx, in, false)
		}})
	register(&Tool{Name: "download_app_installers", Label: "Préparer les installeurs sur la clé", Kind: Action, Timeout: time.Hour, NoRestore: true,
		Description: "Télécharge sur la clé, sans rien installer, les installeurs officiels vérifiés (" + appsList() + "), pour installer plus tard chez un client sans bonne connexion. Ne modifie pas le PC.",
		Schema:      obj(map[string]any{"apps": appsSchema}, "apps"),
		validate:    validateApps,
		native: func(ctx context.Context, in map[string]any) (string, error) {
			in["use_cache"] = false
			return runApps(ctx, in, true)
		}})
}
