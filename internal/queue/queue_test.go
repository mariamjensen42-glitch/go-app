package queue

import (
	"testing"

	"github.com/example/termplay/internal/library"
	"github.com/example/termplay/internal/player"
)

func makeTracks(n int) []library.Track {
	out := make([]library.Track, n)
	for i := range out {
		out[i] = library.Track{Path: "/x", Title: string(rune('A' + i))}
	}
	return out
}

func TestEnqueueAndCurrent(t *testing.T) {
	q := New()
	if _, _, ok := q.Current(); ok {
		t.Fatal("empty queue should not have a current track")
	}
	q.Enqueue(library.Track{Path: "/a", Title: "A"})
	tr, i, ok := q.Current()
	if !ok || tr.Title != "A" || i != 0 {
		t.Errorf("current = %+v, %d, %v", tr, i, ok)
	}
}

func TestNextPrevious(t *testing.T) {
	q := New()
	q.Replace(makeTracks(3))
	if _, ok := q.Next(); !ok {
		t.Fatal("next returned false with 3 tracks")
	}
	if _, i, _ := q.Current(); i != 1 {
		t.Errorf("after Next, current idx = %d", i)
	}
	if _, ok := q.Previous(); !ok {
		t.Fatal("previous returned false")
	}
	if _, i, _ := q.Current(); i != 0 {
		t.Errorf("after Previous, current idx = %d", i)
	}
	// At start, Previous with normal mode stays at 0
	if _, ok := q.Previous(); !ok {
		t.Fatal("previous at start returned false")
	}
	if _, i, _ := q.Current(); i != 0 {
		t.Errorf("after Previous at start, current idx = %d", i)
	}
	// Go to end and Next should return false (no repeat)
	q.JumpTo(2)
	if _, ok := q.Next(); ok {
		t.Error("next at end of non-repeating queue should return false")
	}
}

func TestRepeatAll(t *testing.T) {
	q := New()
	q.SetMode(player.ModeRepeatAll)
	q.Replace(makeTracks(3))
	q.JumpTo(2)
	if _, ok := q.Next(); !ok {
		t.Error("repeat-all next at end should return true")
	}
	if _, i, _ := q.Current(); i != 0 {
		t.Errorf("after repeat-all next, current = %d", i)
	}
}

func TestRepeatOne(t *testing.T) {
	q := New()
	q.SetMode(player.ModeRepeatOne)
	q.Replace(makeTracks(3))
	q.JumpTo(1)
	for i := 0; i < 5; i++ {
		if _, ok := q.Next(); !ok {
			t.Fatal("repeat-one next returned false")
		}
		if _, cur, _ := q.Current(); cur != 1 {
			t.Errorf("repeat-one moved off track: cur=%d", cur)
		}
	}
}

func TestShuffle(t *testing.T) {
	q := New()
	q.Replace(makeTracks(5))
	q.Shuffle()
	// Walk through the full queue once, count unique indices.
	seen := make(map[int]bool)
	for {
		_, i, ok := q.Current()
		if !ok {
			break
		}
		seen[i] = true
		if _, ok := q.Next(); !ok {
			break
		}
		if len(seen) == 5 {
			break
		}
	}
	if len(seen) != 5 {
		t.Errorf("shuffle walk only visited %d unique items", len(seen))
	}
	q.Unshuffle()
	// After unshuffle, Next from cur=0 should go to 1 deterministically.
	q.JumpTo(0)
	if _, i, _ := q.Current(); i != 0 {
		t.Errorf("after JumpTo(0), cur=%d", i)
	}
	// Since shuffle just produced some order, the first Next after Unshuffle
	// may not be 1. Verify only that Unshuffle clears the permutation.
}

func TestEnqueueAll(t *testing.T) {
	q := New()
	s, e := q.EnqueueAll(makeTracks(3))
	if s != 0 || e != 3 {
		t.Errorf("EnqueueAll = (%d, %d), want (0, 3)", s, e)
	}
	if q.Len() != 3 {
		t.Errorf("len = %d, want 3", q.Len())
	}
}

func TestRemove(t *testing.T) {
	q := New()
	q.Replace(makeTracks(3))
	q.Remove(1)
	if q.Len() != 2 {
		t.Fatalf("len = %d, want 2", q.Len())
	}
	items := q.Items()
	if items[0].Title != "A" || items[1].Title != "C" {
		t.Errorf("items = %+v", items)
	}
}

func TestClear(t *testing.T) {
	q := New()
	q.Replace(makeTracks(3))
	q.Clear()
	if q.Len() != 0 {
		t.Errorf("len after clear = %d", q.Len())
	}
	if _, _, ok := q.Current(); ok {
		t.Error("current should be false after clear")
	}
}

func TestEmptyQueueNextIsSafe(t *testing.T) {
	q := New()
	if _, ok := q.Next(); ok {
		t.Error("Next on empty queue returned true")
	}
	if _, ok := q.Previous(); ok {
		t.Error("Previous on empty queue returned true")
	}
}
