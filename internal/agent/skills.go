package agent

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Skill est une procédure de diagnostic au format SKILL.md de Claude Code :
// un frontmatter (name, description) puis le corps en Markdown.
type Skill struct {
	Name        string
	Description string
	Body        string
	Path        string
}

// LoadSkills lit dir/<skill>/SKILL.md (et dir/*.md pour la simplicité).
func LoadSkills(dir string) []Skill {
	var files []string
	if m, _ := filepath.Glob(filepath.Join(dir, "*", "SKILL.md")); m != nil {
		files = append(files, m...)
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "*.md")); m != nil {
		files = append(files, m...)
	}
	var out []Skill
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		s := parseSkill(string(b))
		s.Path = f
		if s.Name == "" {
			if filepath.Base(f) == "SKILL.md" {
				s.Name = filepath.Base(filepath.Dir(f))
			} else {
				s.Name = strings.TrimSuffix(filepath.Base(f), ".md")
			}
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func parseSkill(text string) Skill {
	text = strings.TrimPrefix(text, "\uFEFF")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var s Skill
	if strings.HasPrefix(text, "---\n") {
		rest := text[4:]
		if i := strings.Index(rest, "\n---"); i >= 0 {
			front := rest[:i]
			body := rest[i+4:]
			for _, line := range strings.Split(front, "\n") {
				k, v, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}
				v = strings.Trim(strings.TrimSpace(v), `"'`)
				switch strings.TrimSpace(k) {
				case "name":
					s.Name = v
				case "description":
					s.Description = v
				}
			}
			s.Body = strings.TrimSpace(body)
			return s
		}
	}
	s.Body = strings.TrimSpace(text)
	return s
}
