package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Action is a high-level user intent dispatched by the key matcher.
type Action int

const (
	ActionNone Action = iota
	ActionTogglePause
	ActionNext
	ActionPrevious
	ActionVolumeUp
	ActionVolumeDown
	ActionSeekForward
	ActionSeekBackward
	ActionSeekForwardLong
	ActionSeekBackwardLong
	ActionSearch
	ActionPlaySelected
	ActionAddToQueue
	ActionSwitchView
	ActionToggleShuffle
	ActionCycleRepeat
	ActionHelp
	ActionQuit
)

// KeyMap maps user-friendly action names to Bubble Tea key strings.
type KeyMap struct {
	TogglePause       string
	Next              string
	Previous          string
	VolumeUp          string
	VolumeDown        string
	SeekForward       string
	SeekBackward      string
	SeekForwardLong   string
	SeekBackwardLong  string
	Search            string
	PlaySelected      string
	AddToQueue        string
	SwitchView        string
	ToggleShuffle     string
	CycleRepeat       string
	Help              string
	Quit              string
}

// DefaultKeyMap is the default keymap (Vim-style + arrow keys).
func DefaultKeyMap() KeyMap {
	return KeyMap{
		TogglePause:      "space",
		Next:             "n",
		Previous:         "p",
		VolumeUp:         ">",
		VolumeDown:       "<",
		SeekForward:      "right",
		SeekBackward:     "left",
		SeekForwardLong:  "shift+right",
		SeekBackwardLong: "shift+left",
		Search:           "/",
		PlaySelected:     "enter",
		AddToQueue:       "a",
		SwitchView:       "tab",
		ToggleShuffle:    "s",
		CycleRepeat:      "r",
		Help:             "?",
		Quit:             "q",
	}
}

// Match returns the action corresponding to msg.String(), or ActionNone.
func (k KeyMap) Match(msg tea.KeyMsg) Action {
	s := msg.String()
	switch s {
	case k.TogglePause:
		return ActionTogglePause
	case k.Next:
		return ActionNext
	case k.Previous:
		return ActionPrevious
	case k.VolumeUp:
		return ActionVolumeUp
	case k.VolumeDown:
		return ActionVolumeDown
	case k.SeekForward:
		return ActionSeekForward
	case k.SeekBackward:
		return ActionSeekBackward
	case k.SeekForwardLong:
		return ActionSeekForwardLong
	case k.SeekBackwardLong:
		return ActionSeekBackwardLong
	case k.Search:
		return ActionSearch
	case k.PlaySelected:
		return ActionPlaySelected
	case k.AddToQueue:
		return ActionAddToQueue
	case k.SwitchView:
		return ActionSwitchView
	case k.ToggleShuffle:
		return ActionToggleShuffle
	case k.CycleRepeat:
		return ActionCycleRepeat
	case k.Help:
		return ActionHelp
	case k.Quit, "ctrl+c":
		return ActionQuit
	}
	return ActionNone
}

// HelpEntries returns a human-readable table of bindings for the help view.
func (k KeyMap) HelpEntries() [][2]string {
	return [][2]string{
		{k.TogglePause, "play / pause"},
		{k.Next, "next track"},
		{k.Previous, "previous track"},
		{k.VolumeUp, "volume up"},
		{k.VolumeDown, "volume down"},
		{k.SeekForward, "seek +5s"},
		{k.SeekBackward, "seek -5s"},
		{k.SeekForwardLong, "seek +30s"},
		{k.SeekBackwardLong, "seek -30s"},
		{k.Search, "search library"},
		{k.PlaySelected, "play selected"},
		{k.AddToQueue, "add to queue"},
		{k.SwitchView, "switch view"},
		{k.ToggleShuffle, "toggle shuffle"},
		{k.CycleRepeat, "cycle repeat"},
		{k.Help, "toggle help"},
		{k.Quit, "quit"},
	}
}
