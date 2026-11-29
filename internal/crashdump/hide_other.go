//go:build !windows

package crashdump

import "os/exec"

func hide(cmd *exec.Cmd) {}
