//go:build !windows

package console

import (
	"os"
	"os/exec"
)

// Setup ne fait rien hors Windows.
func Setup() {}

func disableEcho() func() {
	cmd := exec.Command("stty", "-echo")
	cmd.Stdin = os.Stdin
	if cmd.Run() != nil {
		return func() {}
	}
	return func() {
		c := exec.Command("stty", "echo")
		c.Stdin = os.Stdin
		_ = c.Run()
	}
}
