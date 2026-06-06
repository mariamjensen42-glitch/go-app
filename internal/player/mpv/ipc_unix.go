//go:build !windows

package mpv

import (
	"net"
	"os"
	"time"
)

// newEndpoint returns an ipc path (unix socket) inside a fresh temp dir.
func newEndpoint() (string, error) { return buildSocketPath() }

// ipcArg formats the --input-ipc-server flag value for unix sockets.
func ipcArg(path string) string { return "--input-ipc-server=" + path }

// dialEndpoint opens a connection to the unix socket at path, retrying
// for up to timeout because mpv may not have created it yet.
func dialEndpoint(path string, timeout time.Duration) (net.Conn, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		c, err := net.Dial("unix", path)
		if err == nil {
			return c, nil
		}
		lastErr = err
		time.Sleep(50 * time.Millisecond)
	}
	if lastErr == nil {
		lastErr = os.ErrNotExist
	}
	return nil, lastErr
}

// cleanupEndpoint removes the socket file (and its temp dir).
func cleanupEndpoint(path string) {
	_ = os.RemoveAll(path)
}
