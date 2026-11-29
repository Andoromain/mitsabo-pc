// Package ps exécute des scripts PowerShell et des commandes natives Windows
// et renvoie leur sortie sous forme de texte (JSON pour les scripts).
package ps

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"
)

// Prélude ajouté à chaque script : sortie UTF-8, erreurs bloquantes,
// pas de barre de progression.
const prelude = `$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
`

// RunScript exécute body avec les paramètres params (accessibles via $P dans
// le script) et renvoie le JSON produit par le script.
// Le corps du script doit renvoyer un objet PowerShell : il est converti en
// JSON par le wrapper.
func RunScript(ctx context.Context, body string, params map[string]any, timeout time.Duration) (string, error) {
	if params == nil {
		params = map[string]any{}
	}
	pj, err := json.Marshal(params)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString(prelude)
	// Here-string littérale : le JSON compact tient sur une ligne,
	// il ne peut donc pas contenir la séquence de fin « '@ » en début de ligne.
	sb.WriteString("$P = ConvertFrom-Json @'\n")
	sb.Write(pj)
	sb.WriteString("\n'@\n")
	sb.WriteString("try {\n$R = & {\n")
	sb.WriteString(body)
	sb.WriteString("\n}\nConvertTo-Json -InputObject $R -Depth 6 -Compress\n")
	sb.WriteString("} catch {\nConvertTo-Json -InputObject @{ error = $_.Exception.Message } -Compress\n}\n")

	dir := filepath.Join(os.TempDir(), "mitsabo")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "mk-*.ps1")
	if err != nil {
		return "", err
	}
	path := f.Name()
	defer os.Remove(path)
	// BOM UTF-8 : Windows PowerShell 5.1 lit sinon le fichier en ANSI.
	if _, err := f.Write(append([]byte{0xEF, 0xBB, 0xBF}, []byte(sb.String())...)); err != nil {
		f.Close()
		return "", err
	}
	f.Close()

	stdout, stderr, err := run(ctx, timeout, "powershell.exe",
		"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", path)
	out := strings.TrimSpace(stdout)
	// Garder la dernière ligne JSON valide (un avertissement peut précéder).
	if !json.Valid([]byte(out)) {
		lines := strings.Split(out, "\n")
		out = ""
		for i := len(lines) - 1; i >= 0; i-- {
			if l := strings.TrimSpace(lines[i]); json.Valid([]byte(l)) {
				out = l
				break
			}
		}
	}
	if out == "" {
		msg := strings.TrimSpace(stderr)
		if msg == "" && err == nil {
			return "null", nil
		}
		if err == nil {
			err = fmt.Errorf("sortie inattendue")
		}
		return "", fmt.Errorf("%v : %s", err, Tail(msg, 4))
	}
	return out, nil
}

// RunNative exécute une commande native (sfc, dism, netsh…) et renvoie sa sortie
// texte nettoyée (gère l'UTF-16 de sfc et les retours chariot de progression).
func RunNative(ctx context.Context, timeout time.Duration, name string, args ...string) (string, error) {
	stdout, stderr, err := run(ctx, timeout, name, args...)
	if s := strings.TrimSpace(stderr); s != "" {
		stdout += "\n" + s
	}
	return stdout, err
}

func run(ctx context.Context, timeout time.Duration, name string, args ...string) (string, string, error) {
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	hideWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	text, errText := decode(stdout.Bytes()), decode(stderr.Bytes())
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return text, errText, fmt.Errorf("délai dépassé (%s)", timeout)
	}
	if ctx.Err() != nil {
		return text, errText, fmt.Errorf("annulé")
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return text, errText, fmt.Errorf("code de sortie %d", ee.ExitCode())
		}
		return text, errText, err
	}
	return text, errText, nil
}

// decode convertit la sortie d'un processus en UTF-8 valide.
func decode(b []byte) string {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		b = b[2:]
		return utf16le(b)
	}
	// Heuristique : beaucoup d'octets nuls => UTF-16LE (cas de sfc.exe).
	if len(b) > 8 && bytes.Count(b, []byte{0}) > len(b)/4 {
		return utf16le(b)
	}
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	return strings.ToValidUTF8(string(b), "?")
}

func utf16le(b []byte) string {
	if len(b)%2 == 1 {
		b = b[:len(b)-1]
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	return strings.ReplaceAll(string(utf16.Decode(u)), "\x00", "")
}

// Tail renvoie les n dernières lignes non vides, en traitant les « \r » des
// barres de progression comme des fins de ligne.
func Tail(s string, n int) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(l); t != "" {
			lines = append(lines, t)
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
