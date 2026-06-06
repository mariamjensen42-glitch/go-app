package player

import "time"

// Event is the marker interface for player events.
type Event interface{ event() }

// PositionUpdate is emitted whenever the playback position changes.
type PositionUpdate struct {
	Pos time.Duration
	Dur time.Duration
}

// TrackLoaded is emitted when a new track has been loaded into the player.
type TrackLoaded struct {
	Path string
}

// EndOfTrack is emitted when the current track finishes naturally
// (e.g. reaching the end of the file).
type EndOfTrack struct{}

// PausedChanged is emitted whenever the paused flag flips.
type PausedChanged struct {
	Paused bool
}

// VolumeChanged is emitted whenever the volume changes.
type VolumeChanged struct {
	Volume int
}

// Idle is emitted when the player has no track loaded.
type Idle struct{}

// Error is emitted for non-fatal errors. The player remains usable.
type Error struct{ Err error }

func (PositionUpdate) event() {}
func (TrackLoaded) event()   {}
func (EndOfTrack) event()    {}
func (PausedChanged) event()  {}
func (VolumeChanged) event()  {}
func (Idle) event()          {}
func (Error) event()         {}
