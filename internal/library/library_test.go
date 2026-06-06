package library

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
)

func TestLibraryAddAndSearch(t *testing.T) {
	lib := New()
	lib.Add(Track{Path: "/a/b/song.mp3", Title: "Hello", Artist: "Adele", Album: "25"})
	lib.Add(Track{Path: "/a/c/song.mp3", Title: "Hello (Live)", Artist: "Adele", Album: "25 (Live)"})
	lib.Add(Track{Path: "/a/d/song.mp3", Title: "Rolling in the Deep", Artist: "Adele", Album: "21"})

	if lib.Len() != 3 {
		t.Fatalf("len = %d, want 3", lib.Len())
	}

	got := lib.Search("adele")
	if len(got) != 3 {
		t.Errorf("search 'adele' = %d, want 3", len(got))
	}

	got = lib.Search("live")
	if len(got) != 1 || got[0].Path != "/a/c/song.mp3" {
		t.Errorf("search 'live' returned %v", got)
	}

	got = lib.Search("rolling")
	if len(got) != 1 {
		t.Errorf("search 'rolling' = %d, want 1", len(got))
	}

	if got := lib.Search(""); len(got) != 3 {
		t.Errorf("empty search = %d, want 3", len(got))
	}

	if t1, ok := lib.FindByPath("/a/b/song.mp3"); !ok || t1.Title != "Hello" {
		t.Errorf("FindByPath = %+v %v", t1, ok)
	}
}

func TestArtistsAndAlbums(t *testing.T) {
	lib := New()
	lib.Add(Track{Path: "x", Artist: "B", Album: "y"})
	lib.Add(Track{Path: "y", Artist: "A", Album: "y"})
	lib.Add(Track{Path: "z", Artist: "B", Album: "z"})

	artists := lib.Artists()
	if len(artists) != 2 || artists[0] != "A" || artists[1] != "B" {
		t.Errorf("artists = %v", artists)
	}
	albums := lib.Albums()
	if len(albums) != 2 || albums[0] != "y" || albums[1] != "z" {
		t.Errorf("albums = %v", albums)
	}
}

func TestScannerFindsSupportedFiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("path-join semantics differ on windows in this test")
	}
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "a.mp3"), "fake mp3")
	mustWrite(t, filepath.Join(root, "b.flac"), "fake flac")
	mustWrite(t, filepath.Join(root, "ignore.txt"), "nope")
	mustWrite(t, filepath.Join(root, "sub", "c.opus"), "fake opus")
	mustMkdir(t, filepath.Join(root, ".hidden"))
	mustWrite(t, filepath.Join(root, ".hidden", "d.mp3"), "should skip")
	mustWrite(t, filepath.Join(root, "node_modules", "e.mp3"), "should skip")
	mustMkdir(t, filepath.Join(root, "node_modules"))
	mustWrite(t, filepath.Join(root, "node_modules", "e.mp3"), "should skip")

	lib, err := Load(context.Background(), ScanOptions{
		Roots: []LibrarySource{{Path: root}},
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if lib.Len() != 3 {
		t.Fatalf("len = %d, want 3", lib.Len())
	}

	// Sorted by title; titles fall back to filename stem.
	titles := []string{}
	for _, tr := range lib.Tracks() {
		titles = append(titles, tr.Title)
	}
	sort.Strings(titles)
	want := []string{"a", "b", "c"}
	for i, w := range want {
		if titles[i] != w {
			t.Errorf("titles[%d] = %q, want %q", i, titles[i], w)
		}
	}
}

func TestScannerMaxDepth(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, "a"))
	mustMkdir(t, filepath.Join(root, "a", "b"))
	mustWrite(t, filepath.Join(root, "a", "b", "deep.mp3"), "")

	lib, err := Load(context.Background(), ScanOptions{
		Roots: []LibrarySource{{Path: root, MaxDepth: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if lib.Len() != 0 {
		t.Errorf("len = %d, want 0 (depth 1)", lib.Len())
	}

	lib, err = Load(context.Background(), ScanOptions{
		Roots: []LibrarySource{{Path: root, MaxDepth: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if lib.Len() != 1 {
		t.Errorf("len = %d, want 1 (depth 2)", lib.Len())
	}
}

func TestScannerMaxFileSize(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "small.mp3"), "12")
	big := filepath.Join(root, "big.mp3")
	mustWrite(t, big, string(make([]byte, 0)))
	// grow big
	f, err := os.OpenFile(big, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(make([]byte, 1024)); err != nil {
		t.Fatal(err)
	}
	f.Close()

	lib, err := Load(context.Background(), ScanOptions{
		Roots: []LibrarySource{{Path: root, MaxFileSizeBytes: 512}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if lib.Len() != 1 {
		t.Errorf("len = %d, want 1", lib.Len())
	}
}

func TestScannerNonexistentRootErrors(t *testing.T) {
	_, err := Load(context.Background(), ScanOptions{
		Roots: []LibrarySource{{Path: filepath.Join(t.TempDir(), "missing")}},
	})
	if err == nil {
		t.Fatal("expected error for nonexistent root")
	}
}

func mustWrite(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustMkdir(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
}
