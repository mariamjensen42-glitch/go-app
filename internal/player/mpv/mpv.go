// Package mpv implements the player.Player interface by spawning an mpv
// subprocess and communicating with it via its JSON IPC protocol.
package mpv

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/example/termplay/internal/library"
	"github.com/example/termplay/internal/logging"
	"github.com/example/termplay/internal/player"
)

// MPV is a player.Player backed by an mpv subprocess.
type MPV struct {
	binary string
	args   []string

	// IPC endpoint. On Unix this is a socket path; on Windows a pipe name.
	endpoint string

	cmd  *exec.Cmd
	conn net.Conn

	// writeMu serializes writes to conn. Concurrent goroutines may call
	// send(); the mutex ensures their JSON frames are not interleaved.
	writeMu sync.Mutex

	mu      sync.Mutex
	state   state
	nextID  atomic.Int64
	pending map[int64]chan response

	events chan player.Event

	closed  atomic.Bool
	done    chan struct{}
	waited  chan struct{} // closed once cmd.Wait() has returned
}

// Config configures a new MPV instance.
type Config struct {
	Binary    string   // path to mpv, e.g. "mpv" or "/usr/local/bin/mpv"
	ExtraArgs []string // passthrough arguments
	Volume    int      // 0..130
	Debug     bool     // enable verbose mpv logging
}

// New starts an mpv subprocess and returns a connected MPV player.
// It returns an error if mpv is not on PATH, fails to start, or the
// IPC channel cannot be established within timeout.
func New(ctx context.Context, cfg Config) (*MPV, error) {
	start := time.Now()
	binary := cfg.Binary
	if binary == "" {
		binary = "mpv"
	}
	path, err := exec.LookPath(binary)
	if err != nil {
		return nil, fmt.Errorf("mpv not found on PATH (looked for %q): install it or set player.mpv_path in config", binary)
	}

	endpoint, err := newEndpoint()
	if err != nil {
		return nil, fmt.Errorf("create ipc endpoint: %w", err)
	}

	volume := cfg.Volume
	if volume <= 0 {
		volume = 80
	}
	args := []string{
		"--no-terminal",
		"--idle=yes",
		"--force-window=no",
		"--no-video",
		"--audio-display=no",
		"--keep-open=no",
		"--no-config",
		"--input-vo-keyboard=no",
		"--msg-level=all=error",
		"--volume=" + strconv.Itoa(volume),
		ipcArg(endpoint),
	}
	args = append(args, cfg.ExtraArgs...)
	// Use null audio output by default to avoid ALSA/PulseAudio failures
	// in headless environments. Users with real audio can override via
	// extra_args (the last occurrence wins on mpv's command line).
	args = append(args, "--ao=null")

	cmd := exec.CommandContext(ctx, path, args...)
	// mpv writes some chatter to stderr; only capture if debug.
	if cfg.Debug {
		cmd.Stderr = os.Stderr
		cmd.Stdout = os.Stdout
	} else {
		cmd.Stderr = io.Discard
		cmd.Stdout = io.Discard
	}
	// Put the child in its own process group so SIGINT doesn't cascade.
	setProcAttr(cmd)

	logging.Debug("starting mpv: %s %s", path, strings.Join(args, " "))
	if err := cmd.Start(); err != nil {
		cleanupEndpoint(endpoint)
		return nil, fmt.Errorf("start mpv: %w", err)
	}

	m := &MPV{
		binary:   path,
		args:     args,
		endpoint: endpoint,
		cmd:      cmd,
		state:    state{Volume: volume, Paused: true},
		pending:  make(map[int64]chan response),
		events:   make(chan player.Event, 64),
		done:     make(chan struct{}),
		waited:   make(chan struct{}),
	}

	conn, err := dialEndpoint(endpoint, 5*time.Second)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		cleanupEndpoint(endpoint)
		return nil, fmt.Errorf("connect to mpv ipc: %w", err)
	}
	m.conn = conn
	fmt.Fprintf(os.Stderr, "DEBUG: mpv connected to %s in %s\n", endpoint, time.Since(start))

	// Start the read loop BEFORE issuing commands so responses are not
	// dropped while they queue in the socket receive buffer.
	go m.readLoop()
	go m.waitExit()

	// Observe properties we care about so the server pushes changes.
	for _, prop := range []string{"time-pos", "duration", "pause", "volume", "path"} {
		if err := m.send(context.Background(), []any{"observe_property", int64(1), prop}); err != nil {
			logging.Warn("observe %s: %v", prop, err)
		}
	}

	return m, nil
}

// Events returns the channel of player events.
func (m *MPV) Events() <-chan player.Event { return m.events }

// State returns the current player state snapshot.
func (m *MPV) State() player.State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return player.State{
		Track:    m.state.Track,
		Position: m.state.Position,
		Duration: m.state.Duration,
		Paused:   m.state.Paused,
		Volume:   m.state.Volume,
	}
}

// Close stops mpv and releases resources. Safe to call multiple times.
func (m *MPV) Close() error {
	if !m.closed.CompareAndSwap(false, true) {
		return nil
	}
	close(m.done)
	// Ask mpv to quit gracefully.
	if m.conn != nil {
		_ = m.send(context.Background(), []any{"quit"})
		_ = m.conn.Close()
	}
	// Fallback: if mpv is still alive after 2s, hard-kill it.
	if m.cmd != nil && m.cmd.Process != nil {
		select {
		case <-m.waited:
			// waitExit has already reaped the process.
		case <-time.After(2 * time.Second):
			_ = m.cmd.Process.Kill()
			<-m.waited
		}
	} else if m.cmd != nil {
		<-m.waited
	}
	cleanupEndpoint(m.endpoint)
	return nil
}

// Load replaces the current track.
func (m *MPV) Load(ctx context.Context, t library.Track) error {
	if t.Path == "" {
		return errors.New("empty track path")
	}
	m.mu.Lock()
	m.state.Track = t
	m.state.Position = 0
	m.state.Duration = 0
	m.mu.Unlock()

	// loadfile with replace=play. options "start=+0" ensures it starts
	// from the beginning even if mpv remembers a position.
	err := m.send(ctx, []any{"loadfile", t.Path, "replace", "start=+0"})
	if err != nil {
		return err
	}
	// loadfile is async; emit TrackLoaded eagerly so the UI can update.
	m.emit(player.TrackLoaded{Path: t.Path})
	return nil
}

// TogglePause flips the paused flag.
func (m *MPV) TogglePause() error { return m.send(context.Background(), []any{"cycle", "pause"}) }

// Pause explicitly pauses.
func (m *MPV) Pause() error { return m.send(context.Background(), []any{"set_property", "pause", true}) }

// Resume explicitly resumes.
func (m *MPV) Resume() error { return m.send(context.Background(), []any{"set_property", "pause", false}) }

// Seek jumps by a relative delta in seconds.
func (m *MPV) Seek(delta time.Duration) error {
	return m.send(context.Background(), []any{"seek", delta.Seconds(), "relative"})
}

// SetVolume sets the volume in 0..130 (mpv's range).
func (m *MPV) SetVolume(percent int) error {
	if percent < 0 {
		percent = 0
	}
	if percent > 130 {
		percent = 130
	}
	return m.send(context.Background(), []any{"set_property", "volume", percent})
}

// VolumeUp adjusts volume up by delta, clamped to 130.
func (m *MPV) VolumeUp(delta int) error {
	m.mu.Lock()
	cur := m.state.Volume
	m.mu.Unlock()
	return m.SetVolume(cur + delta)
}

// VolumeDown adjusts volume down by delta, clamped to 0.
func (m *MPV) VolumeDown(delta int) error {
	m.mu.Lock()
	cur := m.state.Volume
	m.mu.Unlock()
	return m.SetVolume(cur - delta)
}

// Stop unloads the current track. The mpv instance stays alive and idle.
func (m *MPV) Stop() error {
	return m.send(context.Background(), []any{"stop"})
}

// ---------------------------------------------------------------------------
// internal types
// ---------------------------------------------------------------------------

// state is the private, mutex-guarded state. Public State is built on top.
type state struct {
	Track    library.Track
	Position time.Duration
	Duration time.Duration
	Paused   bool
	Volume   int
}

// response represents a single JSON line from mpv.
type response struct {
	// Request replies
	Error      string          `json:"error"`
	ErrorStr   string          `json:"errorString,omitempty"`
	Data       json.RawMessage `json:"data,omitempty"`
	RequestID  int64           `json:"request_id,omitempty"`

	// Event replies
	Event string `json:"event,omitempty"`
	Name  string `json:"name,omitempty"`
	ID    int64  `json:"id,omitempty"`
}

func (m *MPV) emit(ev player.Event) {
	if m.closed.Load() {
		return
	}
	select {
	case m.events <- ev:
	case <-m.done:
	default:
		// Channel full; drop the event to avoid blocking the IPC reader.
	}
}

func (m *MPV) waitExit() {
	defer close(m.waited)
	err := m.cmd.Wait()
	if err != nil {
		logging.Debug("mpv Wait returned: %v", err)
	}
	if m.closed.CompareAndSwap(false, true) {
		// We weren't already closed, so emit the error and trigger
		// shutdown. The Close() path is safe to take.
		m.emit(player.Error{Err: fmt.Errorf("mpv exited: %w", err)})
		m.Close()
	}
}

func (m *MPV) readLoop() {
	defer close(m.events)
	reader := bufio.NewReader(m.conn)
	for {
		select {
		case <-m.done:
			return
		default:
		}
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if !errors.Is(err, io.EOF) && !m.closed.Load() {
				logging.Debug("mpv read: %v", err)
			}
			return
		}
		line = []byte(strings.TrimRight(string(line), "\r\n"))
		if len(line) == 0 {
			continue
		}
		var r response
		if err := json.Unmarshal(line, &r); err != nil {
			logging.Debug("mpv parse: %v line=%q", err, line)
			continue
		}
		if r.Event != "" {
			m.handleEvent(r)
			continue
		}
		// It's a reply to a request we sent.
		m.mu.Lock()
		ch, ok := m.pending[r.RequestID]
		if ok {
			delete(m.pending, r.RequestID)
		}
		m.mu.Unlock()
		if ok {
			ch <- r
			close(ch)
		}
	}
}

func (m *MPV) handleEvent(r response) {
	switch r.Event {
	case "file-loaded":
		m.emit(player.TrackLoaded{Path: ""})
	case "end-file":
		m.emit(player.EndOfTrack{})
		m.emit(player.Idle{})
	case "idle":
		m.emit(player.Idle{})
	case "property-change":
		m.applyProperty(r.Name, r.Data)
	case "client-message":
		// ignored
	default:
		logging.Debug("unhandled mpv event: %s", r.Event)
	}
}

func (m *MPV) applyProperty(name string, raw json.RawMessage) {
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	switch name {
	case "time-pos":
		var f float64
		if err := json.Unmarshal(raw, &f); err == nil {
			m.state.Position = time.Duration(f * float64(time.Second))
			m.emit(player.PositionUpdate{Pos: m.state.Position, Dur: m.state.Duration})
		}
	case "duration":
		var f float64
		if err := json.Unmarshal(raw, &f); err == nil {
			m.state.Duration = time.Duration(f * float64(time.Second))
		}
	case "pause":
		var b bool
		if err := json.Unmarshal(raw, &b); err == nil {
			m.state.Paused = b
			m.emit(player.PausedChanged{Paused: b})
		}
	case "volume":
		var f float64
		if err := json.Unmarshal(raw, &f); err == nil {
			m.state.Volume = int(f + 0.5)
			m.emit(player.VolumeChanged{Volume: m.state.Volume})
		}
	case "path":
		// No-op; we already know the path.
	}
}

// send is the synchronous IPC command sender. Each command gets a unique
// request_id and the response is matched by it.
func (m *MPV) send(ctx context.Context, command []any) error {
	if m.closed.Load() {
		return errors.New("player is closed")
	}
	id := m.nextID.Add(1)
	payload, err := json.Marshal(struct {
		Command   []any `json:"command"`
		RequestID int64 `json:"request_id"`
	}{Command: command, RequestID: id})
	if err != nil {
		return err
	}
	payload = append(payload, '\n')

	ch := make(chan response, 1)
	m.mu.Lock()
	m.pending[id] = ch
	conn := m.conn
	m.mu.Unlock()
	if conn == nil {
		return errors.New("no connection")
	}

	m.writeMu.Lock()
	_, werr := conn.Write(payload)
	m.writeMu.Unlock()
	if werr != nil {
		m.mu.Lock()
		delete(m.pending, id)
		m.mu.Unlock()
		return fmt.Errorf("write ipc: %w", werr)
	}

	select {
	case r := <-ch:
		if r.Error != "success" {
			if r.ErrorStr != "" {
				return fmt.Errorf("mpv: %s: %s", r.Error, r.ErrorStr)
			}
			return fmt.Errorf("mpv: %s", r.Error)
		}
		return nil
	case <-time.After(5 * time.Second):
		m.mu.Lock()
		delete(m.pending, id)
		m.mu.Unlock()
		return errors.New("mpv ipc timeout")
	case <-ctx.Done():
		return ctx.Err()
	}
}

// endpoint helpers wired in by ipc_unix.go / ipc_windows.go.

// scratchDirForIPC returns a writable temp directory used to host the
// socket/pipe name.
func scratchDirForIPC() (string, error) {
	return os.MkdirTemp("", "termplay-mpv-*")
}

// socketPath builds a deterministic per-process path inside a fresh
// temp dir. Used on unix-like systems.
func socketPath() (string, error) {
	dir, err := scratchDirForIPC()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ipc.sock"), nil
}

// buildSocketPath returns a clean path with no existing socket file.
func buildSocketPath() (string, error) {
	p, err := socketPath()
	if err != nil {
		return "", err
	}
	_ = os.RemoveAll(p)
	return p, nil
}
