package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/example/termplay/internal/config"
	"github.com/example/termplay/internal/library"
	"github.com/example/termplay/internal/player"
	"github.com/example/termplay/internal/queue"
)

// App is the root Bubble Tea model.
type App struct {
	cfg     *config.Config
	theme   Theme
	keys    KeyMap
	player  player.Player
	lib     *library.Library
	queue   *queue.Queue

	libraryView *libraryView
	queueView   *queueView
	playerView  *playerView
	helpView    *helpView

	view View
	// status is a short message shown at the bottom of the screen.
	status string
	err    string

	width  int
	height int

	// scanning reflects whether the background scan is still running.
	scanning bool
	scanCount int

	// playerEvents is the channel of player events. readPlayerEvents
	// returns a tea.Cmd that pulls the next event and produces a Msg.
}

// Options bundles runtime dependencies for the App.
type Options struct {
	Config *config.Config
	Player player.Player
	// NoMpv, when true, runs the UI without a real player. Useful for
	// debugging layouts or running on systems where mpv is not installed.
	NoMpv bool
}

// New returns a new App.
func New(opts Options) *App {
	cfg := opts.Config
	theme := NewTheme(cfg.Theme)
	keys := KeyMap{
		TogglePause:      cfg.KeyBindings["toggle_pause"],
		Next:             cfg.KeyBindings["next"],
		Previous:         cfg.KeyBindings["previous"],
		VolumeUp:         cfg.KeyBindings["volume_up"],
		VolumeDown:       cfg.KeyBindings["volume_down"],
		SeekForward:      cfg.KeyBindings["seek_forward"],
		SeekBackward:     cfg.KeyBindings["seek_backward"],
		SeekForwardLong:  cfg.KeyBindings["seek_forward_long"],
		SeekBackwardLong: cfg.KeyBindings["seek_backward_long"],
		Search:           cfg.KeyBindings["search"],
		PlaySelected:     cfg.KeyBindings["play_selected"],
		AddToQueue:       cfg.KeyBindings["add_to_queue"],
		SwitchView:       cfg.KeyBindings["switch_view"],
		ToggleShuffle:    cfg.KeyBindings["toggle_shuffle"],
		CycleRepeat:      cfg.KeyBindings["cycle_repeat"],
		Help:             cfg.KeyBindings["help"],
		Quit:             cfg.KeyBindings["quit"],
	}

	return &App{
		cfg:     cfg,
		theme:   theme,
		keys:    keys,
		player:  opts.Player,
		queue:   queue.New(),
		lib:     library.New(),

		libraryView: newLibraryView(theme, keys),
		queueView:   newQueueView(theme),
		playerView:  newPlayerView(theme),
		helpView:    newHelpView(theme, keys),

		view:     ViewLibrary,
		scanCount: 0,
	}
}

// Init is the Bubble Tea init hook. It kicks off the library scan and
// starts reading player events.
func (a *App) Init() tea.Cmd {
	a.scanning = true
	cmds := []tea.Cmd{
		a.scanLibrary(),
		a.readPlayerEvents(),
		a.tickPosition(),
	}
	return tea.Batch(cmds...)
}

// Update is the Bubble Tea update loop.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.layout()
		return a, nil

	case libraryLoadedMsg:
		a.scanning = false
		if msg.err != nil {
			a.err = msg.err.Error()
			return a, nil
		}
		a.lib = msg.library
		a.libraryView.SetTracks(a.lib.Tracks())
		a.status = fmt.Sprintf("loaded %d tracks", a.lib.Len())
		return a, nil

	case scanProgressMsg:
		a.scanCount = msg.count
		return a, nil

	case trackLoadedMsg:
		if msg.err != nil {
			a.err = msg.err.Error()
		} else {
			a.queue.JumpTo(0)
		}
		return a, nil

	case playerEventMsg:
		a.handlePlayerEvent(msg.ev)
		return a, a.readPlayerEvents()

	case positionTickMsg:
		// Re-render at least once per second to keep the progress bar live.
		return a, a.tickPosition()

	case errMsg:
		a.err = msg.err.Error()
		return a, nil

	case tea.KeyMsg:
		return a.handleKey(msg)
	}

	// Forward to active view.
	var cmd tea.Cmd
	switch a.view {
	case ViewLibrary:
		cmd = a.libraryView.Update(msg)
	case ViewQueue:
		cmd = a.queueView.Update(msg)
	}
	return a, cmd
}

func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// When searching, every key goes to the library view's input.
	if a.view == ViewLibrary && a.libraryView.IsSearching() {
		return a, a.libraryView.Update(msg)
	}

	// Help view eats any key to return to library.
	if a.view == ViewHelp {
		a.view = ViewLibrary
		a.layout()
		return a, nil
	}

	act := a.keys.Match(msg)
	if act == ActionNone {
		// Pass through to the active list for navigation.
		var cmd tea.Cmd
		switch a.view {
		case ViewLibrary:
			cmd = a.libraryView.Update(msg)
		case ViewQueue:
			cmd = a.queueView.Update(msg)
		}
		return a, cmd
	}

	switch act {
	case ActionQuit:
		a.shutdown()
		return a, tea.Quit
	case ActionHelp:
		a.view = ViewHelp
		a.layout()
		return a, nil
	case ActionSwitchView:
		switch a.view {
		case ViewLibrary:
			a.view = ViewQueue
		case ViewQueue:
			a.view = ViewLibrary
		}
		a.layout()
		return a, nil
	case ActionSearch:
		if a.view == ViewLibrary {
			return a, a.libraryView.StartSearch()
		}
	case ActionPlaySelected:
		return a, a.playSelected()
	case ActionAddToQueue:
		return a, a.addSelectedToQueue()
	case ActionTogglePause:
		if a.player != nil {
			_ = a.player.TogglePause()
		}
		return a, nil
	case ActionNext:
		return a, a.advance(true)
	case ActionPrevious:
		return a, a.advance(false)
	case ActionVolumeUp:
		if a.player != nil {
			_ = a.player.VolumeUp(5)
		}
		return a, nil
	case ActionVolumeDown:
		if a.player != nil {
			_ = a.player.VolumeDown(5)
		}
		return a, nil
	case ActionSeekForward:
		if a.player != nil {
			_ = a.player.Seek(5 * time.Second)
		}
		return a, nil
	case ActionSeekBackward:
		if a.player != nil {
			_ = a.player.Seek(-5 * time.Second)
		}
		return a, nil
	case ActionSeekForwardLong:
		if a.player != nil {
			_ = a.player.Seek(30 * time.Second)
		}
		return a, nil
	case ActionSeekBackwardLong:
		if a.player != nil {
			_ = a.player.Seek(-30 * time.Second)
		}
		return a, nil
	case ActionToggleShuffle:
		if a.queue.IsShuffled() {
			a.queue.Unshuffle()
			a.playerView.SetShuffle(false)
		} else {
			a.queue.Shuffle()
			a.playerView.SetShuffle(true)
		}
		a.refreshQueueView()
		return a, nil
	case ActionCycleRepeat:
		m := a.queue.Mode()
		switch m {
		case player.ModeNormal:
			a.queue.SetMode(player.ModeRepeatAll)
			a.playerView.SetRepeat("all")
		case player.ModeRepeatAll:
			a.queue.SetMode(player.ModeRepeatOne)
			a.playerView.SetRepeat("one")
		case player.ModeRepeatOne:
			a.queue.SetMode(player.ModeNormal)
			a.playerView.SetRepeat("off")
		}
		return a, nil
	}
	return a, nil
}

func (a *App) handlePlayerEvent(ev player.Event) {
	switch ev := ev.(type) {
	case player.PositionUpdate:
		// Update the local state; the periodic tick will redraw.
	case player.TrackLoaded:
		// Already handled by Load() eager emit.
	case player.EndOfTrack:
		// Auto-advance.
		_ = a.advance(true)
	case player.PausedChanged:
		a.playerView.Update(a.currentTrack(), a.playerView.pos, a.playerView.dur, ev.Paused, a.playerView.volume)
	case player.VolumeChanged:
		a.playerView.Update(a.currentTrack(), a.playerView.pos, a.playerView.dur, a.playerView.paused, ev.Volume)
	case player.Idle:
		// Try to advance to next in queue.
		_ = a.advance(true)
	case player.Error:
		a.err = ev.Err.Error()
	}
}

func (a *App) playSelected() tea.Cmd {
	var track library.Track
	var ok bool
	switch a.view {
	case ViewLibrary:
		track, ok = a.libraryView.Selected()
	case ViewQueue:
		track, ok = a.queueView.Selected()
	}
	if !ok {
		return nil
	}
	// Reset queue to this track only and play.
	a.queue.Replace([]library.Track{track})
	a.refreshQueueView()
	a.playerView.Update(track, 0, 0, false, a.playerView.volume)
	return a.loadCurrent()
}

func (a *App) addSelectedToQueue() tea.Cmd {
	var track library.Track
	var ok bool
	switch a.view {
	case ViewLibrary:
		track, ok = a.libraryView.Selected()
	default:
		return nil
	}
	if !ok {
		return nil
	}
	a.queue.Enqueue(track)
	a.refreshQueueView()
	a.status = fmt.Sprintf("queued %q", track.Title)
	return nil
}

func (a *App) advance(forward bool) tea.Cmd {
	var (
		next library.Track
		ok   bool
	)
	if forward {
		next, ok = a.queue.Next()
	} else {
		next, ok = a.queue.Previous()
	}
	if !ok {
		a.status = "end of queue"
		return nil
	}
	a.refreshQueueView()
	a.playerView.Update(next, 0, 0, false, a.playerView.volume)
	return a.loadCurrent()
}

func (a *App) loadCurrent() tea.Cmd {
	cur, _, ok := a.queue.Current()
	if !ok || a.player == nil {
		return nil
	}
	return func() tea.Msg {
		err := a.player.Load(context.Background(), cur)
		return trackLoadedMsg{track: cur, err: err}
	}
}

func (a *App) refreshQueueView() {
	a.queueView.SetItems(a.queue.Items(), currentIdx(a.queue))
}

func currentIdx(q *queue.Queue) int {
	_, i, ok := q.Current()
	if !ok {
		return -1
	}
	return i
}

func (a *App) currentTrack() library.Track {
	t, _, _ := a.queue.Current()
	return t
}

func (a *App) View() string {
	if a.width == 0 {
		return "starting..."
	}

	var body string
	switch a.view {
	case ViewLibrary:
		body = a.libraryView.View()
	case ViewQueue:
		body = a.queueView.View()
	case ViewHelp:
		body = a.helpView.View()
	}

	player := a.playerView.View()
	status := a.renderStatus()
	gap := strings.Repeat("\n", 1)
	sep := a.theme.Border.Render(strings.Repeat("─", a.width))
	return lipgloss.JoinVertical(lipgloss.Left,
		body,
		gap,
		player,
		sep,
		status,
	)
}

func (a *App) renderStatus() string {
	left := ""
	if a.scanning {
		left = a.theme.Status.Render(fmt.Sprintf("scanning... %d tracks", a.scanCount))
	} else {
		left = a.theme.Status.Render(a.status)
	}
	right := a.theme.Help.Render("[tab] view  [?] help  [q] quit")
	space := a.width - lipgloss.Width(left) - lipgloss.Width(right)
	if space < 1 {
		space = 1
	}
	return left + strings.Repeat(" ", space) + right
}

func (a *App) layout() {
	w, h := a.width, a.height
	// Reserve rows for player bar + status line + separator.
	playerRows := 5
	statusRows := 1
	contentH := h - playerRows - statusRows - 2
	if contentH < 3 {
		contentH = 3
	}
	a.libraryView.SetSize(w, contentH)
	a.queueView.SetSize(w, contentH)
	a.helpView.SetSize(w, contentH)
	a.playerView.SetSize(w)
}

func (a *App) scanLibrary() tea.Cmd {
	return func() tea.Msg {
		sources := make([]library.LibrarySource, 0, len(a.cfg.Library))
		for _, s := range a.cfg.Library {
			sources = append(sources, library.LibrarySource{
				Path:             s.Path,
				MaxDepth:         s.MaxDepth,
				MaxFileSizeBytes: s.MaxFileSizeBytes,
			})
		}
		opts := library.ScanOptions{
			Roots:         sources,
			MaxFileSize:   a.cfg.Scanner.MaxFileSizeBytes,
			FollowSymlinks: a.cfg.Scanner.FollowSymlinks,
			BatchSize:     64,
		}
		ctx := context.Background()
		lib := library.New()
		tracks, errc := library.Scan(ctx, opts)
		count := 0
		for batch := range tracks {
			lib.AddBatch(batch)
			count += len(batch)
		}
		var firstErr error
		for err := range errc {
			if firstErr == nil {
				firstErr = err
			}
		}
		return libraryLoadedMsg{library: lib, err: firstErr}
	}
}

func (a *App) readPlayerEvents() tea.Cmd {
	if a.player == nil {
		return nil
	}
	return func() tea.Msg {
		ev, ok := <-a.player.Events()
		if !ok {
			return nil
		}
		return playerEventMsg{ev: ev}
	}
}

func (a *App) tickPosition() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		if a.player != nil {
			st := a.player.State()
			a.playerView.Update(st.Track, st.Position, st.Duration, st.Paused, st.Volume)
		}
		return positionTickMsg(t)
	})
}

func (a *App) shutdown() {
	if a.player != nil {
		_ = a.player.Close()
	}
}

// placeholder to keep unused list import honest when no items yet.
var _ = list.New
