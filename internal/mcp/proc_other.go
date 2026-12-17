//go:build !windows

package mcp

import "os/exec"

func hideWindow(*exec.Cmd) {}

func killTree(cmd *exec.Cmd) {
	if cmd.Process != nil {
		cmd.Process.Kill()
	}
}
