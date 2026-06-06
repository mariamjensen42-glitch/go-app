package library

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// SupportedExt lists the audio file extensions the scanner indexes.
var SupportedExt = map[string]struct{}{
	".mp3":  {},
	".flac": {},
	".ogg":  {},
	".opus": {},
	".m4a":  {},
	".aac":  {},
	".wav":  {},
	".wma":  {},
	".ape":  {},
	".wv":   {},
}

// ScanOptions tunes the recursive scanner.
type ScanOptions struct {
	// Roots is the list of directories to walk.
	Roots []LibrarySource
	// MaxFileSize, when > 0, skips files larger than this. When 0, files
	// of any size are processed (the caller is expected to set a default).
	MaxFileSize int64
	// FollowSymlinks controls whether symlinked directories are descended.
	FollowSymlinks bool
	// BatchSize is the number of tracks sent on the result channel per
	// flush. 0 means flush one at a time.
	BatchSize int
}

// LibrarySource is duplicated from config to keep the library package
// free of config imports. It is structurally compatible.
type LibrarySource struct {
	Path             string
	MaxDepth         int
	MaxFileSizeBytes int64
}

// Scan walks the configured roots, sending batches of Tracks on the
// returned channel. The error channel receives at most one error (the
// first non-fatal one encountered); when the walk is complete both
// channels are closed.
func Scan(ctx context.Context, opts ScanOptions) (<-chan []Track, <-chan error) {
	out := make(chan []Track)
	errc := make(chan error, 1)
	go func() {
		defer close(out)
		defer close(errc)
		var (
			batch    = make([]Track, 0, defaultBatchSize(opts.BatchSize))
			flushNow = func() {
				if len(batch) == 0 {
					return
				}
				select {
				case <-ctx.Done():
				case out <- batch:
				}
				batch = make([]Track, 0, cap(batch))
			}
		)
		for _, src := range opts.Roots {
			if err := ctx.Err(); err != nil {
				errc <- err
				return
			}
			err := walkRoot(ctx, src, opts, func(t Track) {
				batch = append(batch, t)
				if opts.BatchSize > 0 && len(batch) >= opts.BatchSize {
					flushNow()
				}
			})
			if err != nil {
				// Continue scanning other roots even on error.
				errc <- err
			}
		}
		flushNow()
	}()
	return out, errc
}

func defaultBatchSize(requested int) int {
	if requested <= 0 {
		return 64
	}
	return requested
}

func walkRoot(ctx context.Context, src LibrarySource, opts ScanOptions, emit func(Track)) error {
	if src.Path == "" {
		return errors.New("empty library path")
	}
	info, err := os.Stat(src.Path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New(src.Path + " is not a directory")
	}

	maxSize := src.MaxFileSizeBytes
	if maxSize == 0 {
		maxSize = opts.MaxFileSize
	}

	maxDepth := src.MaxDepth
	if maxDepth < 0 {
		maxDepth = 0
	}
	return walkDir(ctx, src.Path, 0, int(maxDepth), int(maxSize), opts.FollowSymlinks, emit)
}

func walkDir(ctx context.Context, dir string, depth, maxDepth, maxSize int, follow bool, emit func(Track)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if maxDepth > 0 && depth > maxDepth {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := e.Name()
		if isSkippedDir(name) {
			continue
		}
		full := filepath.Join(dir, name)
		if e.IsDir() {
			if err := walkDir(ctx, full, depth+1, maxDepth, maxSize, follow, emit); err != nil {
				return err
			}
			continue
		}
		// Symlink handling
		if e.Type()&fs.ModeSymlink != 0 {
			li, err := os.Stat(full)
			if err != nil {
				continue
			}
			if li.IsDir() {
				if !follow {
					continue
				}
				if err := walkDir(ctx, full, depth+1, maxDepth, maxSize, follow, emit); err != nil {
					return err
				}
				continue
			}
		}
		ext := strings.ToLower(filepath.Ext(name))
		if _, ok := SupportedExt[ext]; !ok {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if maxSize > 0 && info.Size() > int64(maxSize) {
			continue
		}
		emit(readMetadata(full, info.Size()))
	}
	return nil
}

func isSkippedDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case "node_modules", "_macosx", "lost+found":
		return true
	}
	return false
}

// Load is a convenience that runs Scan to completion and returns the
// populated Library. It is useful for one-shot consumers (e.g. the CLI
// startup) and for tests.
func Load(ctx context.Context, opts ScanOptions) (*Library, error) {
	tracks, errc := Scan(ctx, opts)
	lib := New()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for batch := range tracks {
			lib.AddBatch(batch)
		}
	}()
	wg.Wait()
	var firstErr error
	for err := range errc {
		if firstErr == nil {
			firstErr = err
		}
	}
	return lib, firstErr
}
