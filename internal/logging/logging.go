// Package logging is a thin wrapper around the stdlib log package that
// respects a debug flag and writes to a file under the user cache dir.
package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

var (
	std = log.New(os.Stderr, "", log.LstdFlags|log.Lmicroseconds)
	dbg = log.New(io.Discard, "", log.LstdFlags|log.Lmicroseconds)
)

// Setup configures logging according to debug and logFile. If logFile is
// non-empty it is opened (truncated) and both standard and debug logs go
// there. debug=true additionally enables debug output on stderr.
func Setup(debug bool, logFile string) error {
	if logFile != "" {
		if err := os.MkdirAll(filepath.Dir(logFile), 0o755); err != nil {
			return err
		}
		f, err := os.Create(logFile)
		if err != nil {
			return err
		}
		std.SetOutput(f)
		dbg.SetOutput(f)
	}
	if debug {
		dbg.SetOutput(os.Stderr)
	}
	return nil
}

// Debug logs to the debug sink.
func Debug(format string, args ...any) { dbg.Output(2, "DEBUG "+fmt.Sprintf(format, args...)) }

// Info logs to the standard sink.
func Info(format string, args ...any) { std.Output(2, "INFO  "+fmt.Sprintf(format, args...)) }

// Warn logs to the standard sink with a WARN prefix.
func Warn(format string, args ...any) { std.Output(2, "WARN  "+fmt.Sprintf(format, args...)) }

// Error logs to the standard sink with an ERROR prefix.
func Error(format string, args ...any) { std.Output(2, "ERROR "+fmt.Sprintf(format, args...)) }
