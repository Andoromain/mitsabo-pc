//go:build windows

package mcp

import (
	"os/exec"
	"strconv"
	"syscall"
)

// hideWindow : pas de fenêtre console pour le serveur (interface graphique).
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}

// killTree termine le serveur et ses enfants : uvx lance python, qui
// survivrait à uvx seul.
func killTree(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	k := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
	hideWindow(k)
	if k.Run() != nil {
		cmd.Process.Kill()
	}
}
