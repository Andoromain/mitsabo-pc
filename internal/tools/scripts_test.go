package tools

import (
	"regexp"
	"testing"
)

// PowerShell ne distingue pas la casse des variables : « $p » écraserait les
// paramètres « $P » (bug réel : la vérification PID/nom de kill_process
// passait toujours). Aucun script ne doit utiliser $p en minuscules.
func TestNoLowercaseP(t *testing.T) {
	re := regexp.MustCompile(`\$p\b`)
	entries, err := scripts.ReadDir("scripts")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, _ := scripts.ReadFile("scripts/" + e.Name())
		if loc := re.FindIndex(b); loc != nil {
			t.Errorf("%s : variable $p (masque $P) à l'octet %d", e.Name(), loc[0])
		}
	}
}
