package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/example/termplay/internal/library"
)

// libraryView renders the library list with a search input at the top.
type libraryView struct {
	theme    Theme
	keys     KeyMap
	list     list.Model
	input    textinput.Model
	searching bool
	all      []library.Track
	filtered []library.Track
	width    int
	height   int
}

func newLibraryView(theme Theme, keys KeyMap) *libraryView {
	ti := textinput.New()
	ti.Placeholder = "search title, artist, album..."
	ti.Prompt = "🔎 "
	ti.CharLimit = 80
	ti.PromptStyle = theme.SearchPrompt

	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(false)
	l.Title = "Library"
	l.Styles.Title = theme.Title

	return &libraryView{theme: theme, keys: keys, list: l, input: ti, filtered: []library.Track{}}
}

func (v *libraryView) SetSize(w, h int) {
	v.width = w
	v.height = h
	// Reserve 1 row for search, 1 for the title (title is rendered by App).
	v.list.SetSize(w, h-2)
}

func (v *libraryView) SetTracks(all []library.Track) {
	v.all = all
	v.filtered = v.all
	v.refreshList()
}

func (v *libraryView) Selected() (library.Track, bool) {
	item := v.list.SelectedItem()
	if item == nil {
		return library.Track{}, false
	}
	if t, ok := item.(trackItem); ok {
		return t.t, true
	}
	return library.Track{}, false
}

func (v *libraryView) StartSearch() tea.Cmd {
	v.searching = true
	v.input.Focus()
	return textinput.Blink
}

func (v *libraryView) StopSearch() {
	v.searching = false
	v.input.Blur()
	v.input.SetValue("")
	v.filtered = v.all
	v.refreshList()
}

func (v *libraryView) IsSearching() bool { return v.searching }

func (v *libraryView) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if v.searching {
			switch msg.String() {
			case "enter":
				v.StopSearch()
				return nil
			case "esc":
				v.StopSearch()
				return nil
			}
			var cmd tea.Cmd
			v.input, cmd = v.input.Update(msg)
			// Update filter on each keystroke.
			v.filtered = filterTracks(v.all, v.input.Value())
			v.refreshList()
			return cmd
		}
	}
	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	return cmd
}

func (v *libraryView) View() string {
	if v.searching {
		return v.theme.SearchPrompt.Render("/") + " " + v.input.View() + "\n" + v.list.View()
	}
	return v.input.View() + "\n" + v.list.View()
}

func (v *libraryView) refreshList() {
	items := make([]list.Item, len(v.filtered))
	for i, t := range v.filtered {
		items[i] = trackItem{t: t}
	}
	v.list.SetItems(items)
}

func filterTracks(all []library.Track, q string) []library.Track {
	lib := library.New()
	lib.AddBatch(all)
	return lib.Search(q)
}

// trackItem adapts a library.Track to bubbles' list.Item interface.
type trackItem struct {
	t library.Track
}

func (t trackItem) FilterValue() string { return t.t.Title }
func (t trackItem) Title() string {
	artist := t.t.Artist
	if artist != "" {
		return fmt.Sprintf("%s — %s", t.t.Title, artist)
	}
	return t.t.Title
}
func (t trackItem) Description() string {
	parts := []string{}
	if t.t.Album != "" {
		parts = append(parts, t.t.Album)
	}
	if t.t.Duration > 0 {
		parts = append(parts, formatTime(t.t.Duration))
	}
	if t.t.Year > 0 {
		parts = append(parts, fmt.Sprintf("%d", t.t.Year))
	}
	return strings.Join(parts, " · ")
}
