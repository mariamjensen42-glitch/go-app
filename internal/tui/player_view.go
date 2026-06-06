package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/example/termplay/internal/library"
)

// playerView renders the "now playing" bar.
type playerView struct {
	theme   Theme
	track   library.Track
	pos     time.Duration
	dur     time.Duration
	paused  bool
	volume  int
	shuffle bool
	repeat  string
	width   int
}

func newPlayerView(theme Theme) *playerView {
	return &playerView{theme: theme, volume: 80, repeat: "off"}
}

func (v *playerView) SetSize(w int) { v.width = w }

func (v *playerView) Update(track library.Track, pos, dur time.Duration, paused bool, volume int) {
	if track.Path != "" {
		v.track = track
	}
	v.pos = pos
	v.dur = dur
	v.paused = paused
	v.volume = volume
}

func (v *playerView) SetShuffle(on bool) { v.shuffle = on }
func (v *playerView) SetRepeat(label string) { v.repeat = label }

func (v *playerView) View() string {
	if v.track.Path == "" {
		return v.theme.Status.Render("nothing playing — pick a track with " +
			v.theme.SearchPrompt.Render("enter") + " or " +
			v.theme.SearchPrompt.Render("n"))
	}
	state := "▶"
	if v.paused {
		state = "⏸"
	}
	title := v.theme.Playing.Render(fmt.Sprintf("%s %s", state, v.track.Title))
	sub := v.theme.Subtitle.Render(subtitleFor(v.track))

	bar := v.progressBar(v.width-2, v.pos, v.dur)
	timeLine := v.theme.Status.Render(fmt.Sprintf("%s / %s",
		formatTime(v.pos), formatTime(v.dur)))

	right := v.volumeBar(8)
	return lipgloss.JoinVertical(lipgloss.Left,
		title,
		sub,
		bar,
		fmt.Sprintf("%s   %s   shuffle: %s   repeat: %s",
			timeLine, right,
			boolLabel(v.shuffle, v.theme), v.repeat),
	)
}

func (v *playerView) progressBar(width int, pos, dur time.Duration) string {
	if width <= 0 {
		return ""
	}
	pct := 0.0
	if dur > 0 {
		pct = float64(pos) / float64(dur)
		if pct > 1 {
			pct = 1
		}
		if pct < 0 {
			pct = 0
		}
	}
	filled := int(float64(width) * pct)
	empty := width - filled
	return v.theme.ProgressFull.Render(repeat("█", filled)) +
		v.theme.ProgressEmpty.Render(repeat("░", empty))
}

func (v *playerView) volumeBar(width int) string {
	if width <= 0 {
		return ""
	}
	pct := v.volume
	if pct < 0 {
		pct = 0
	}
	if pct > 130 {
		pct = 130
	}
	filled := width * pct / 130
	empty := width - filled
	style := v.theme.VolumeHigh
	if pct < 30 {
		style = v.theme.VolumeLow
	}
	return style.Render(fmt.Sprintf("vol %d ", v.volume)) +
		v.theme.ProgressFull.Render(repeat("█", filled)) +
		v.theme.ProgressEmpty.Render(repeat("░", empty))
}

func subtitleFor(t library.Track) string {
	parts := []string{}
	if t.Artist != "" {
		parts = append(parts, t.Artist)
	}
	if t.Album != "" {
		parts = append(parts, t.Album)
	}
	return joinNonEmpty(parts, " — ")
}

func joinNonEmpty(parts []string, sep string) string {
	out := ""
	for i, p := range parts {
		if p == "" {
			continue
		}
		if i > 0 && out != "" {
			out += sep
		}
		out += p
	}
	return out
}

func repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}

func formatTime(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(d.Seconds())
	m := total / 60
	s := total % 60
	return fmt.Sprintf("%d:%02d", m, s)
}

func boolLabel(b bool, t Theme) string {
	if b {
		return t.Playing.Render("on")
	}
	return t.Status.Render("off")
}
