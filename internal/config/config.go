// Package config lit config.json à côté de l'exécutable et gère la clé API
// chiffrée (AES-256-GCM, clé dérivée du mot de passe par PBKDF2-SHA256).
package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const iterations = 300_000

// Config : réglages de Mitsabo PC.
type Config struct {
	Model     string `json:"model"`
	MaxTokens int    `json:"max_tokens"`
	APIKeyEnc string `json:"api_key_enc,omitempty"`
	Salt      string `json:"salt,omitempty"`
	DryRun    bool   `json:"dry_run"`

	WindowsMCP WindowsMCP `json:"windows_mcp"`

	path string
}

// WindowsMCP : serveur MCP Windows-MCP (https://github.com/CursorTouch/Windows-MCP)
// lancé en local par l'agent pour voir l'écran et piloter Windows.
type WindowsMCP struct {
	// Enabled : nil ou true = utilisé s'il est trouvé ; false = jamais.
	Enabled *bool `json:"enabled,omitempty"`
	// Command : exécutable à lancer. Vide : tools\uv\uvx.exe sur la clé,
	// sinon uvx dans le PATH.
	Command string `json:"command,omitempty"`
	// Args : arguments. Vide : ["windows-mcp==<version>", "serve"].
	Args []string `json:"args,omitempty"`
	// Version de windows-mcp quand Args est vide (vide : dernière version).
	Version string `json:"version,omitempty"`
	// ExcludeTools : outils de Windows-MCP à ne pas exposer (ex. "PowerShell").
	ExcludeTools []string `json:"exclude_tools,omitempty"`
	// ConfirmEachUI : demander l'accord à chaque clic ou saisie au lieu
	// d'un accord unique par intervention.
	ConfirmEachUI bool `json:"confirm_each_ui,omitempty"`
	// StartTimeoutS : délai de démarrage (le premier lancement télécharge
	// Python et les dépendances). Défaut 240 s.
	StartTimeoutS int `json:"start_timeout_s,omitempty"`
	// Offline : ne rien télécharger (cache uv déjà rempli sur la clé).
	Offline bool `json:"offline,omitempty"`
	// Env : variables supplémentaires (ex. WINDOWS_MCP_SCREENSHOT_SCALE).
	Env map[string]string `json:"env,omitempty"`
}

// On indique si Windows-MCP doit être utilisé.
func (w WindowsMCP) On() bool { return w.Enabled == nil || *w.Enabled }

// Load lit baseDir/config.json (valeurs par défaut si absent).
func Load(baseDir string) (*Config, error) {
	c := &Config{Model: "claude-sonnet-5-5", MaxTokens: 4096, path: filepath.Join(baseDir, "config.json")}
	b, err := os.ReadFile(c.path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, c); err != nil {
		return c, err
	}
	if c.MaxTokens <= 0 {
		c.MaxTokens = 4096
	}
	return c, nil
}

// Save écrit config.json.
func (c *Config) Save() error {
	b, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(c.path, b, 0o600)
}

// HasKey indique si une clé chiffrée est enregistrée.
func (c *Config) HasKey() bool { return c.APIKeyEnc != "" }

func derive(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, iterations, 32)
}

// SetKey chiffre la clé API avec le mot de passe et l'enregistre.
func (c *Config) SetKey(apiKey, password string) error {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	k, err := derive(password, salt)
	if err != nil {
		return err
	}
	block, _ := aes.NewCipher(k)
	gcm, _ := cipher.NewGCM(block)
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	ct := gcm.Seal(nonce, nonce, []byte(apiKey), nil)
	c.Salt = base64.StdEncoding.EncodeToString(salt)
	c.APIKeyEnc = base64.StdEncoding.EncodeToString(ct)
	return c.Save()
}

// ErrBadPassword : mot de passe incorrect ou fichier modifié.
var ErrBadPassword = errors.New("mot de passe incorrect")

// Key déchiffre la clé API.
func (c *Config) Key(password string) (string, error) {
	salt, err := base64.StdEncoding.DecodeString(c.Salt)
	if err != nil {
		return "", err
	}
	ct, err := base64.StdEncoding.DecodeString(c.APIKeyEnc)
	if err != nil {
		return "", err
	}
	k, err := derive(password, salt)
	if err != nil {
		return "", err
	}
	block, _ := aes.NewCipher(k)
	gcm, _ := cipher.NewGCM(block)
	if len(ct) < gcm.NonceSize() {
		return "", ErrBadPassword
	}
	pt, err := gcm.Open(nil, ct[:gcm.NonceSize()], ct[gcm.NonceSize():], nil)
	if err != nil {
		return "", ErrBadPassword
	}
	return string(pt), nil
}
