package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// helpView renders a static key-binding cheat sheet.
type helpView struct {
	theme Theme
	keys  KeyMap
	width int
	height int
}

func newHelpView(theme Theme, keys KeyMap) *helpView {
	return &helpView{theme: theme, keys: keys}
}

func (v *helpView) SetSize(w, h int) {
	v.width = w
	v.height = h
}

func (v *helpView) View() string {
	title := v.theme.Title.Render("Key bindings")
	entries := v.keys.HelpEntries()
	rows := make([]string, 0, len(entries)+1)
	keyCol := v.theme.Playing
	descCol := v.theme.Status

	keyWidth := 0
	for _, e := range entries {
		if len(e[0]) > keyWidth {
			keyWidth = len(e[0])
		}
	}
	for _, e := range entries {
		k := keyCol.Render(padRight(e[0], keyWidth))
		d := descCol.Render(e[1])
		rows = append(rows, k+"  "+d)
	}
	body := strings.Join(rows, "\n")
	return lipgloss.JoinVertical(lipgloss.Left, title, body)
}

func padRight(s string, w int) string {
	if len(s) >= w {
		return s
	}
	return s + strings.Repeat(" ", w-len(s))
}
