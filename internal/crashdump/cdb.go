package crashdump

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Deep : résultat de « !analyze -v » du débogueur Microsoft (cdb.exe).
type Deep struct {
	Module    string   `json:"module,omitempty"`    // MODULE_NAME
	Image     string   `json:"image,omitempty"`     // IMAGE_NAME
	Version   string   `json:"version,omitempty"`   // IMAGE_VERSION
	Process   string   `json:"process,omitempty"`   // PROCESS_NAME
	Symbol    string   `json:"symbol,omitempty"`    // SYMBOL_NAME
	Bucket    string   `json:"bucket,omitempty"`    // FAILURE_BUCKET_ID
	Code      string   `json:"code,omitempty"`      // BUGCHECK_CODE
	Exception string   `json:"exception,omitempty"` // EXCEPTION_CODE_STR (vidage d'application)
	Stack     []string `json:"stack,omitempty"`     // premières lignes de STACK_TEXT
	Error     string   `json:"error,omitempty"`
	Duration  float64  `json:"duration_s"`
}

// FindCDB cherche cdb.exe : sur la clé (tools\debuggers), puis dans les
// Windows Kits et WinDbg installés.
func FindCDB(baseDir string) string {
	cands := []string{
		filepath.Join(baseDir, "tools", "debuggers", "x64", "cdb.exe"),
		filepath.Join(baseDir, "tools", "debuggers", "cdb.exe"),
		filepath.Join(baseDir, "tools", "cdb.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Windows Kits", "10", "Debuggers", "x64", "cdb.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Windows Kits", "10", "Debuggers", "x64", "cdb.exe"),
	}
	for _, c := range cands {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	if m, _ := filepath.Glob(filepath.Join(os.Getenv("ProgramFiles"), "WindowsApps", "Microsoft.WinDbg_*", "amd64", "cdb.exe")); len(m) > 0 {
		return m[len(m)-1]
	}
	return ""
}

var reField = regexp.MustCompile(`^([A-Z0-9_]+):\s+(.+)$`)

// Analyze lance « !analyze -v » sur un vidage. symCache est le dossier de
// cache des symboles Microsoft (téléchargés depuis msdl.microsoft.com).
func Analyze(ctx context.Context, cdb, dump, symCache string, timeout time.Duration) Deep {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	_ = os.MkdirAll(symCache, 0o755)
	sym := "srv*" + symCache + "*https://msdl.microsoft.com/download/symbols"
	cmd := exec.CommandContext(ctx, cdb, "-z", dump, "-y", sym, "-c", ".symfix+ "+symCache+"; .reload; !analyze -v; q")
	hide(cmd)
	out, err := cmd.Output()
	d := ParseAnalyze(string(out))
	d.Duration = float64(int(time.Since(start).Seconds()*10)) / 10
	if ctx.Err() != nil {
		d.Error = "délai dépassé (symboles trop longs à télécharger ?)"
	} else if err != nil && d.Module == "" && d.Image == "" {
		d.Error = err.Error()
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if len(lines) > 4 {
			lines = lines[len(lines)-4:]
		}
		if t := strings.TrimSpace(strings.Join(lines, " | ")); t != "" {
			d.Error += " : " + t
		}
	}
	return d
}

// ParseAnalyze extrait les champs utiles de la sortie de !analyze -v.
func ParseAnalyze(out string) Deep {
	var d Deep
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	inStack := false
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r ")
		if inStack {
			if strings.TrimSpace(line) == "" || len(d.Stack) >= 10 {
				inStack = false
				continue
			}
			// « adresse adresse : args : module!fonction+offset » -> on garde la fin.
			if i := strings.LastIndex(line, " : "); i >= 0 {
				line = line[i+3:]
			}
			d.Stack = append(d.Stack, strings.TrimSpace(line))
			continue
		}
		if strings.HasPrefix(line, "STACK_TEXT:") {
			inStack = true
			continue
		}
		m := reField.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		v := strings.TrimSpace(m[2])
		switch m[1] {
		case "MODULE_NAME":
			d.Module = v
		case "IMAGE_NAME":
			d.Image = v
		case "IMAGE_VERSION":
			d.Version = v
		case "EXCEPTION_CODE_STR":
			d.Exception = v
		case "PROCESS_NAME":
			d.Process = v
		case "SYMBOL_NAME":
			d.Symbol = v
		case "FAILURE_BUCKET_ID":
			d.Bucket = v
		case "BUGCHECK_CODE":
			d.Code = v
		}
	}
	return d
}
