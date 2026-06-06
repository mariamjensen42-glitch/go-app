package tui

import (
	"time"

	"github.com/example/termplay/internal/library"
	"github.com/example/termplay/internal/player"
)

// View identifies which screen the app is currently showing.
type View int

const (
	ViewLibrary View = iota
	ViewQueue
	ViewHelp
)

// libraryLoadedMsg is sent when the background scan finishes.
type libraryLoadedMsg struct {
	library *library.Library
	err     error
}

// trackLoadedMsg confirms a track has been pushed to the player.
type trackLoadedMsg struct {
	track library.Track
	err   error
}

// scanProgressMsg reports incremental scan results so the UI can show
// a "scanning..." indicator.
type scanProgressMsg struct {
	count int
}

// playerEventMsg wraps a player event into a Bubble Tea message.
type playerEventMsg struct {
	ev player.Event
}

// positionTickMsg fires once per second to drive the progress bar.
type positionTickMsg time.Time

// errMsg surfaces non-fatal errors to the status bar.
type errMsg struct {
	err error
}
