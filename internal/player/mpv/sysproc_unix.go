//go:build !windows
// +build !windows

package mpv

import (
	"os/exec"
	"syscall"
)

// setProcAttr puts the mpv child in its own process group so that
// terminal SIGINT doesn't cascade into it.
func setProcAttr(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
}
