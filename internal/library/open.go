package library

import "os"

// openForTag is a tiny indirection so tests can inject a different
// opener (e.g. for mock files) without touching dhowden/tag.
var openForTag = func(path string) (*os.File, error) {
	return os.Open(path)
}
