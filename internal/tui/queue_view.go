package tui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/example/termplay/internal/library"
	"github.com/example/termplay/internal/player"
)

// queueView shows the play queue with the current track highlighted.
type queueView struct {
	theme Theme
	list  list.Model
	width int
	height int
	currentIdx int
}

func newQueueView(theme Theme) *queueView {
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetShowTitle(false)
	return &queueView{theme: theme, list: l}
}

func (v *queueView) SetSize(w, h int) {
	v.width = w
	v.height = h
	v.list.SetSize(w, h)
}

func (v *queueView) SetItems(tracks []library.Track, current int) {
	v.currentIdx = current
	items := make([]list.Item, len(tracks))
	for i, t := range tracks {
		items[i] = trackItem{t: t}
	}
	v.list.SetItems(items)
	if current >= 0 && current < len(items) {
		v.list.Select(current)
	}
}

func (v *queueView) Selected() (library.Track, bool) {
	item := v.list.SelectedItem()
	if item == nil {
		return library.Track{}, false
	}
	if t, ok := item.(trackItem); ok {
		return t.t, true
	}
	return library.Track{}, false
}

func (v *queueView) Mode() player.Mode { return player.ModeNormal }

func (v *queueView) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	return cmd
}

func (v *queueView) View() string {
	header := v.theme.Title.Render("Queue")
	return lipgloss.JoinVertical(lipgloss.Left, header, v.list.View())
}
