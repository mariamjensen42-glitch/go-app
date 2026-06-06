package mpv

import "os/exec"

// execLookPathImpl is a small indirection that lets tests mock exec.LookPath
// if we ever need to. Default implementation is the stdlib.
var execLookPathImpl = func(name string) (string, error) {
	return exec.LookPath(name)
}
