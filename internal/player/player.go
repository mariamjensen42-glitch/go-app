// Package player defines the Player interface and shared types used to
// drive the audio backend (currently mpv via JSON IPC).
package player

import (
	"context"
	"time"

	"github.com/example/termplay/internal/library"
)

// Mode reports the queue's playback mode.
type Mode int

const (
	// ModeNormal stops at the end of the queue.
	ModeNormal Mode = iota
	// ModeRepeatAll loops back to the first track when the queue ends.
	ModeRepeatAll
	// ModeRepeatOne replays the current track indefinitely.
	ModeRepeatOne
)

// String returns a user-facing label for the mode.
func (m Mode) String() string {
	switch m {
	case ModeRepeatAll:
		return "repeat-all"
	case ModeRepeatOne:
		return "repeat-one"
	default:
		return "normal"
	}
}

// State captures a point-in-time snapshot of the player.
type State struct {
	Track    library.Track
	Position time.Duration
	Duration time.Duration
	Paused   bool
	Volume   int
}

// Player is the contract every audio backend must satisfy.
type Player interface {
	// Load plays the given track. Any currently playing track is stopped.
	Load(ctx context.Context, t library.Track) error
	// TogglePause flips between playing and paused.
	TogglePause() error
	// Pause explicitly pauses playback.
	Pause() error
	// Resume explicitly resumes playback.
	Resume() error
	// Seek jumps by a relative duration from the current position.
	Seek(delta time.Duration) error
	// SetVolume sets the volume in 0..130 (mpv's range).
	SetVolume(percent int) error
	// VolumeUp / VolumeDown adjust the volume by the given delta (clamped).
	VolumeUp(delta int) error
	VolumeDown(delta int) error
	// Stop halts playback and unloads the current track.
	Stop() error
	// State returns a snapshot.
	State() State
	// Events delivers asynchronous state changes. The channel is closed
	// when Close is called or the underlying subprocess dies.
	Events() <-chan Event
	// Close stops the backend and releases resources.
	Close() error
}
