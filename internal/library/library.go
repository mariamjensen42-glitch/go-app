// Package library implements the in-memory music library index, the
// recursive filesystem scanner, and metadata extraction.
package library

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// Track is a single playable file. It is safe to copy by value.
type Track struct {
	// Path is the absolute path on disk.
	Path string
	// Title is the human-readable title, falling back to the file stem.
	Title string
	// Artist is empty when the file has no tags.
	Artist string
	// Album is empty when the file has no tags.
	Album string
	// AlbumArtist may be empty even when Artist is set.
	AlbumArtist string
	// TrackNo is 0 when unknown.
	TrackNo int
	// DiscNo is 0 when unknown.
	DiscNo int
	// Year is 0 when unknown.
	Year int
	// Duration is the parsed track length, 0 when unknown.
	Duration time.Duration
	// Size is the file size in bytes.
	Size int64
	// AddedAt is when the scanner indexed this track.
	AddedAt time.Time
}

// Library holds an immutable slice of tracks plus a path→index map for
// O(1) deduplication. All exported methods are safe for concurrent use.
type Library struct {
	mu     sync.RWMutex
	tracks []Track
	index  map[string]int
}

// New returns an empty Library.
func New() *Library {
	return &Library{index: make(map[string]int)}
}

// Add inserts t into the library. If a track with the same Path already
// exists it is replaced and its slice position is returned.
func (l *Library) Add(t Track) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if i, ok := l.index[t.Path]; ok {
		l.tracks[i] = t
		return i
	}
	i := len(l.tracks)
	l.tracks = append(l.tracks, t)
	l.index[t.Path] = i
	return i
}

// AddBatch inserts many tracks. It is faster than calling Add in a loop
// because it takes the write lock only once.
func (l *Library) AddBatch(ts []Track) {
	if len(ts) == 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, t := range ts {
		if i, ok := l.index[t.Path]; ok {
			l.tracks[i] = t
			continue
		}
		i := len(l.tracks)
		l.tracks = append(l.tracks, t)
		l.index[t.Path] = i
	}
}

// Len returns the number of tracks.
func (l *Library) Len() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.tracks)
}

// Tracks returns a snapshot copy of every track. Order is insertion order.
func (l *Library) Tracks() []Track {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Track, len(l.tracks))
	copy(out, l.tracks)
	return out
}

// Get returns the track at index i. The second return is false if i is
// out of range.
func (l *Library) Get(i int) (Track, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if i < 0 || i >= len(l.tracks) {
		return Track{}, false
	}
	return l.tracks[i], true
}

// FindByPath returns the track with the given path, or false.
func (l *Library) FindByPath(path string) (Track, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if i, ok := l.index[path]; ok {
		return l.tracks[i], true
	}
	return Track{}, false
}

// Search returns tracks whose Title, Artist, Album, or path contain any
// of the given tokens (case-insensitive). An empty query returns every
// track in insertion order. Results are sorted by Title.
func (l *Library) Search(query string) []Track {
	tokens := tokenize(query)
	l.mu.RLock()
	defer l.mu.RUnlock()
	if len(tokens) == 0 {
		out := make([]Track, len(l.tracks))
		copy(out, l.tracks)
		sort.SliceStable(out, func(i, j int) bool { return lessTitle(out[i], out[j]) })
		return out
	}
	out := make([]Track, 0, len(l.tracks)/4+1)
	for _, t := range l.tracks {
		if matchesAll(t, tokens) {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return lessTitle(out[i], out[j]) })
	return out
}

// Artists returns a sorted, deduplicated list of artists.
func (l *Library) Artists() []string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	set := make(map[string]struct{})
	for _, t := range l.tracks {
		if t.Artist != "" {
			set[t.Artist] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for a := range set {
		out = append(out, a)
	}
	sort.Strings(out)
	return out
}

// Albums returns a sorted, deduplicated list of albums.
func (l *Library) Albums() []string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	set := make(map[string]struct{})
	for _, t := range l.tracks {
		if t.Album != "" {
			set[t.Album] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for a := range set {
		out = append(out, a)
	}
	sort.Strings(out)
	return out
}

func tokenize(s string) []string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return nil
	}
	return strings.Fields(s)
}

func matchesAll(t Track, tokens []string) bool {
	hay := strings.ToLower(strings.Join([]string{
		t.Title, t.Artist, t.Album, t.AlbumArtist, t.Path,
	}, " "))
	for _, tok := range tokens {
		if !strings.Contains(hay, tok) {
			return false
		}
	}
	return true
}

func lessTitle(a, b Track) bool {
	if a.Title == b.Title {
		return a.Artist < b.Artist
	}
	return a.Title < b.Title
}
