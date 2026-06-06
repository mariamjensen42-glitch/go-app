// Package tui implements the Bubble Tea user interface for termplay.
package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// Theme is a bag of lipgloss styles used by every view.
type Theme struct {
	Title         lipgloss.Style
	Subtitle      lipgloss.Style
	Selected      lipgloss.Style
	Playing       lipgloss.Style
	Status        lipgloss.Style
	Help          lipgloss.Style
	ProgressFull  lipgloss.Style
	ProgressEmpty lipgloss.Style
	VolumeHigh    lipgloss.Style
	VolumeLow     lipgloss.Style
	SearchPrompt  lipgloss.Style
	Error         lipgloss.Style
	Border        lipgloss.Style
}

// NewTheme returns the named theme.
func NewTheme(name string) Theme {
	switch name {
	case "solarized":
		return solarized()
	case "monokai":
		return monokai()
	default:
		return defaultTheme()
	}
}

func defaultTheme() Theme {
	cyan := lipgloss.Color("#00AFD7")
	magenta := lipgloss.Color("#D700AF")
	green := lipgloss.Color("#5FAF00")
	gray := lipgloss.Color("#8A8A8A")
	red := lipgloss.Color("#D70000")
	yellow := lipgloss.Color("#D78700")

	return Theme{
		Title:         lipgloss.NewStyle().Bold(true).Foreground(cyan).Margin(0, 1),
		Subtitle:      lipgloss.NewStyle().Foreground(gray).Italic(true),
		Selected:      lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(cyan),
		Playing:       lipgloss.NewStyle().Bold(true).Foreground(green),
		Status:        lipgloss.NewStyle().Foreground(gray),
		Help:          lipgloss.NewStyle().Foreground(gray).Margin(0, 1),
		ProgressFull:  lipgloss.NewStyle().Foreground(green),
		ProgressEmpty: lipgloss.NewStyle().Foreground(gray),
		VolumeHigh:    lipgloss.NewStyle().Foreground(green),
		VolumeLow:     lipgloss.NewStyle().Foreground(yellow),
		SearchPrompt:  lipgloss.NewStyle().Bold(true).Foreground(magenta),
		Error:         lipgloss.NewStyle().Bold(true).Foreground(red),
		Border:        lipgloss.NewStyle().Foreground(cyan),
	}
}

func solarized() Theme {
	base := lipgloss.Color("#268BD2")
	accent := lipgloss.Color("#B58900")
	emphasis := lipgloss.Color("#859900")
	muted := lipgloss.Color("#586E75")
	red := lipgloss.Color("#DC322F")
	return Theme{
		Title:         lipgloss.NewStyle().Bold(true).Foreground(base).Margin(0, 1),
		Subtitle:      lipgloss.NewStyle().Foreground(muted).Italic(true),
		Selected:      lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FDF6E3")).Background(base),
		Playing:       lipgloss.NewStyle().Bold(true).Foreground(emphasis),
		Status:        lipgloss.NewStyle().Foreground(muted),
		Help:          lipgloss.NewStyle().Foreground(muted).Margin(0, 1),
		ProgressFull:  lipgloss.NewStyle().Foreground(emphasis),
		ProgressEmpty: lipgloss.NewStyle().Foreground(muted),
		VolumeHigh:    lipgloss.NewStyle().Foreground(emphasis),
		VolumeLow:     lipgloss.NewStyle().Foreground(accent),
		SearchPrompt:  lipgloss.NewStyle().Bold(true).Foreground(accent),
		Error:         lipgloss.NewStyle().Bold(true).Foreground(red),
		Border:        lipgloss.NewStyle().Foreground(base),
	}
}

func monokai() Theme {
	pink := lipgloss.Color("#F92672")
	green := lipgloss.Color("#A6E22E")
	purple := lipgloss.Color("#AE81FF")
	muted := lipgloss.Color("#75715E")
	red := lipgloss.Color("#F92672")
	yellow := lipgloss.Color("#E6DB74")
	return Theme{
		Title:         lipgloss.NewStyle().Bold(true).Foreground(pink).Margin(0, 1),
		Subtitle:      lipgloss.NewStyle().Foreground(muted).Italic(true),
		Selected:      lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#272822")).Background(yellow),
		Playing:       lipgloss.NewStyle().Bold(true).Foreground(green),
		Status:        lipgloss.NewStyle().Foreground(muted),
		Help:          lipgloss.NewStyle().Foreground(muted).Margin(0, 1),
		ProgressFull:  lipgloss.NewStyle().Foreground(purple),
		ProgressEmpty: lipgloss.NewStyle().Foreground(muted),
		VolumeHigh:    lipgloss.NewStyle().Foreground(green),
		VolumeLow:     lipgloss.NewStyle().Foreground(yellow),
		SearchPrompt:  lipgloss.NewStyle().Bold(true).Foreground(pink),
		Error:         lipgloss.NewStyle().Bold(true).Foreground(red),
		Border:        lipgloss.NewStyle().Foreground(purple),
	}
}
