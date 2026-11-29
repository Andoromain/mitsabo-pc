//go:build windows

package ps

import (
	"os/exec"
	"syscall"
)

// hideWindow évite qu'une fenêtre console s'ouvre pour chaque commande
// (utile pour la future interface graphique).
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
