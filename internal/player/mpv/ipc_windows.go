//go:build windows

package mpv

import (
	"net"
	"os"
	"time"
)

// newEndpoint returns a named-pipe endpoint string (e.g. \\.\pipe\termplay-XXXX).
func newEndpoint() (string, error) {
	f, err := os.CreateTemp("", "termplay-mpv-*.pipe")
	if err != nil {
		return "", err
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return `\\.\pipe\` + baseName(name), nil
}

func baseName(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '\\' || p[i] == '/' {
			return p[i+1:]
		}
	}
	return p
}

// ipcArg formats the --input-ipc-server flag value for windows pipes.
func ipcArg(path string) string { return "--input-ipc-server=" + path }

// dialEndpoint connects to a named pipe, retrying until timeout because
// mpv may not have created the pipe yet.
func dialEndpoint(path string, timeout time.Duration) (net.Conn, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		// Go 1.20+ supports "pipe" as a network type for named pipes.
		c, err := net.Dial("pipe", path)
		if err == nil {
			return c, nil
		}
		lastErr = err
		time.Sleep(100 * time.Millisecond)
	}
	if lastErr == nil {
		lastErr = os.ErrNotExist
	}
	return nil, lastErr
}

// cleanupEndpoint removes any temp file backing the pipe name.
func cleanupEndpoint(path string) {
	// The pipe name is virtual; nothing to delete.
	_ = path
}
