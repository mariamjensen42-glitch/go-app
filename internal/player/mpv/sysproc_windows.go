//go:build windows

package mpv

import "os/exec"

// setProcAttr is a no-op on Windows. mpv is a separate console process
// and signal handling differs; we rely on the explicit Interrupt / Kill
// calls in Close() instead.
func setProcAttr(cmd *exec.Cmd) {}
