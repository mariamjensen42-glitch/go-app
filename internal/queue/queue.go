// Package queue implements a thread-safe play queue with shuffle and
// repeat modes.
package queue

import (
	"math/rand"
	"sync"

	"github.com/example/termplay/internal/library"
	"github.com/example/termplay/internal/player"
)

// Queue holds an ordered list of tracks plus the current position and
// playback mode. All methods are safe for concurrent use.
type Queue struct {
	mu    sync.RWMutex
	items []library.Track
	cur   int
	mode  player.Mode
	// shuffled remembers the original order when shuffle is enabled so
	// toggling it off restores the natural sequence.
	shuffled []int
	rng      *rand.Rand
}

// New returns an empty queue with normal playback mode.
func New() *Queue {
	return &Queue{
		mode: player.ModeNormal,
		rng:  rand.New(rand.NewSource(0xC0FFEE)),
	}
}

// Len returns the number of tracks in the queue.
func (q *Queue) Len() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.items)
}

// Current returns the current track and its index, or false if empty.
func (q *Queue) Current() (library.Track, int, bool) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	if len(q.items) == 0 || q.cur < 0 || q.cur >= len(q.items) {
		return library.Track{}, -1, false
	}
	return q.items[q.cur], q.cur, true
}

// Items returns a snapshot of every track in queue order.
func (q *Queue) Items() []library.Track {
	q.mu.RLock()
	defer q.mu.RUnlock()
	out := make([]library.Track, len(q.items))
	copy(out, q.items)
	return out
}

// Mode returns the current playback mode.
func (q *Queue) Mode() player.Mode {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.mode
}

// SetMode updates the playback mode.
func (q *Queue) SetMode(m player.Mode) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.mode = m
}

// Enqueue appends a track and returns its index.
func (q *Queue) Enqueue(t library.Track) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	idx := len(q.items)
	q.items = append(q.items, t)
	q.shuffleInvalidateLocked()
	if q.cur < 0 && len(q.items) == 1 {
		q.cur = 0
	}
	return idx
}

// EnqueueAll appends many tracks. It returns the indices of the newly
// added entries (a contiguous range).
func (q *Queue) EnqueueAll(ts []library.Track) (start, end int) {
	if len(ts) == 0 {
		return 0, 0
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	start = len(q.items)
	q.items = append(q.items, ts...)
	end = len(q.items)
	q.shuffleInvalidateLocked()
	if q.cur < 0 && len(q.items) > 0 {
		q.cur = 0
	}
	return
}

// Replace replaces the entire queue with the given tracks and resets
// cur to 0. If tracks is non-empty, cur points at the first track.
func (q *Queue) Replace(tracks []library.Track) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append([]library.Track(nil), tracks...)
	q.cur = 0
	q.shuffled = nil
}

// Remove deletes the entry at index i.
func (q *Queue) Remove(i int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if i < 0 || i >= len(q.items) {
		return
	}
	q.items = append(q.items[:i], q.items[i+1:]...)
	if q.cur >= len(q.items) {
		q.cur = len(q.items) - 1
	}
	if q.cur < 0 && len(q.items) > 0 {
		q.cur = 0
	}
	q.shuffleInvalidateLocked()
}

// Clear empties the queue.
func (q *Queue) Clear() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = nil
	q.cur = -1
	q.shuffled = nil
}

// JumpTo moves the cursor to i without changing the underlying order.
func (q *Queue) JumpTo(i int) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if i < 0 || i >= len(q.items) {
		return false
	}
	q.cur = i
	return true
}

// Next advances the cursor according to the current mode. It returns the
// new current track (or false if playback should stop).
func (q *Queue) Next() (library.Track, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return library.Track{}, false
	}
	if q.mode == player.ModeRepeatOne {
		// Stay on the same track.
		return q.items[q.cur], true
	}
	order := q.shuffledOrderLocked()
	pos := -1
	for i, idx := range order {
		if idx == q.cur {
			pos = i
			break
		}
	}
	if pos == -1 {
		q.cur = order[0]
		return q.items[q.cur], true
	}
	next := pos + 1
	if next >= len(order) {
		if q.mode == player.ModeRepeatAll {
			next = 0
		} else {
			return library.Track{}, false
		}
	}
	q.cur = order[next]
	return q.items[q.cur], true
}

// Previous moves the cursor back. Same rules as Next for repeat modes.
func (q *Queue) Previous() (library.Track, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return library.Track{}, false
	}
	order := q.shuffledOrderLocked()
	pos := -1
	for i, idx := range order {
		if idx == q.cur {
			pos = i
			break
		}
	}
	if pos == -1 {
		q.cur = order[len(order)-1]
		return q.items[q.cur], true
	}
	prev := pos - 1
	if prev < 0 {
		if q.mode == player.ModeRepeatAll {
			prev = len(order) - 1
		} else {
			prev = 0
		}
	}
	q.cur = order[prev]
	return q.items[q.cur], true
}

// IsShuffled reports whether shuffle mode is currently active.
func (q *Queue) IsShuffled() bool {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.shuffled != nil
}

// Shuffle randomizes the playback order. The current track is preserved
// as the new starting point.
func (q *Queue) Shuffle() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) <= 1 {
		return
	}
	perm := q.rng.Perm(len(q.items))
	// Rotate so that q.cur is first.
	cur := -1
	for i, idx := range perm {
		if idx == q.cur {
			cur = i
			break
		}
	}
	if cur > 0 {
		perm = append(append([]int{}, perm[cur:]...), perm[:cur]...)
	}
	q.shuffled = perm
}

// Unshuffle restores the natural (insertion) order.
func (q *Queue) Unshuffle() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.shuffled = nil
}

// shuffledOrderLocked returns the playback order, generating it on
// demand if shuffle is active.
func (q *Queue) shuffledOrderLocked() []int {
	if q.shuffled != nil {
		return q.shuffled
	}
	order := make([]int, len(q.items))
	for i := range order {
		order[i] = i
	}
	return order
}

// shuffleInvalidateLocked drops any cached shuffle order.
func (q *Queue) shuffleInvalidateLocked() {
	q.shuffled = nil
}
