package mpv

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/example/termplay/internal/library"
	"github.com/example/termplay/internal/player"
)

// TestIntegration is an end-to-end smoke test that requires mpv on PATH.
// It is skipped if mpv isn't installed.
func TestIntegration(t *testing.T) {
	wav := findWAV(t)
	if wav == "" {
		t.Skip("no test wav available")
	}
	if _, err := execLookPath("mpv"); err != nil {
		t.Skip("mpv not installed")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	m, err := New(ctx, Config{Binary: "mpv", Volume: 50, Debug: true})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer m.Close()

	track := library.Track{Path: wav, Title: "test sine"}
	if err := m.Load(ctx, track); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Drain events for a moment and look for PositionUpdate.
	deadline := time.After(2 * time.Second)
	saw := false
loop:
	for {
		select {
		case ev, ok := <-m.Events():
			if !ok {
				break loop
			}
			if _, isPos := ev.(player.PositionUpdate); isPos {
				saw = true
				break loop
			}
		case <-deadline:
			break loop
		}
	}
	if !saw {
		t.Errorf("no PositionUpdate received within 2s")
	}

	if err := m.Pause(); err != nil {
		t.Errorf("Pause: %v", err)
	}
	if err := m.Resume(); err != nil {
		t.Errorf("Resume: %v", err)
	}
	if err := m.SetVolume(40); err != nil {
		t.Errorf("SetVolume: %v", err)
	}
	if err := m.Stop(); err != nil {
		t.Errorf("Stop: %v", err)
	}
}

func findWAV(t *testing.T) string {
	t.Helper()
	candidates := []string{"/tmp/test.wav"}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	return ""
}

// execLookPath is a tiny wrapper so the test only depends on os/exec
// when actually running. (Splitting the import out keeps `go test`
// from being blocked on missing mpv in linting environments.)
func execLookPath(name string) (string, error) {
	return execLookPathImpl(name)
}
