// Package console : couleurs ANSI, saisie et lecture masquée du mot de passe.
package console

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Couleurs ANSI (activées sous Windows 10+ par Setup).
const (
	Reset  = "\033[0m"
	Bold   = "\033[1m"
	Dim    = "\033[2m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Cyan   = "\033[36m"
)

var in = bufio.NewReader(os.Stdin)

// ReadLine lit une ligne saisie au clavier.
func ReadLine(prompt string) string {
	fmt.Print(prompt)
	s, _ := in.ReadString('\n')
	// PowerShell peut préfixer l'entrée redirigée d'un BOM UTF-8.
	return strings.TrimSpace(strings.TrimPrefix(s, "\uFEFF"))
}

// YesNo demande une confirmation o/n (non par défaut).
func YesNo(prompt string) bool {
	for {
		r := strings.ToLower(ReadLine(prompt + " (o/n) : "))
		switch r {
		case "o", "oui", "y", "yes":
			return true
		case "n", "non", "no", "":
			return false
		}
	}
}

// ReadPassword lit sans afficher les caractères.
func ReadPassword(prompt string) string {
	fmt.Print(prompt)
	restore := disableEcho()
	s, _ := in.ReadString('\n')
	restore()
	fmt.Println()
	return strings.TrimSpace(s)
}
