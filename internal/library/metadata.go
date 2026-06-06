package library

// metadata.go wraps dhowden/tag and falls back to filename-derived values
// when tags are missing.

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/dhowden/tag"
)

// readMetadata extracts tags from path and returns a Track with the best
// available title/artist/album/etc. err is non-nil only for unrecoverable
// errors (e.g. file vanished between scan and tag read); soft errors are
// swallowed and the fallback values are used.
func readMetadata(path string, size int64) Track {
	t := Track{
		Path:    path,
		Title:   fallbackTitle(path),
		Size:    size,
		AddedAt: time.Now(),
	}

	f, err := openForTag(path)
	if err != nil {
		return t
	}
	defer f.Close()

	meta, err := tag.ReadFrom(f)
	if err != nil {
		// Keep filename-derived title.
		return t
	}

	if title := strings.TrimSpace(meta.Title()); title != "" {
		t.Title = title
	}
	t.Artist = strings.TrimSpace(meta.Artist())
	t.Album = strings.TrimSpace(meta.Album())
	t.AlbumArtist = strings.TrimSpace(meta.AlbumArtist())
	t.TrackNo, _ = meta.Track()
	t.DiscNo, _ = meta.Disc()
	t.Year = meta.Year()
	return t
}

// fallbackTitle returns the file stem with extension stripped.
func fallbackTitle(path string) string {
	base := filepath.Base(path)
	if ext := filepath.Ext(base); ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	return base
}
