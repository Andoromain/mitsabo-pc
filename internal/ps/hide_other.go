//go:build !windows

package ps

import "os/exec"

func hideWindow(cmd *exec.Cmd) {}
