package gamelog

import (
	"bytes"
	"encoding/json"
	"io"
	"sync"
)

// a line longer than this is passed through but not parsed, so a runaway
// write cannot grow the buffer indefinitely
const maxLineBytes = 64 * 1024

// Writer sits in front of the builder's stdout. Everything still reaches
// the terminal untouched, and the user-facing lines are additionally kept
// for the editor's console.
//
// Writes arrive in whatever chunks the pipe hands over, so partial lines
// are held until their newline shows up.
type Writer struct {
	mu       sync.Mutex
	mirror   io.Writer
	store    *Store
	leftover []byte
}

func NewWriter(mirror io.Writer, store *Store) *Writer {
	return &Writer{mirror: mirror, store: store}
}

func (w *Writer) Write(p []byte) (int, error) {
	// the terminal keeps seeing everything, developer logs included
	if w.mirror != nil {
		if _, err := w.mirror.Write(p); err != nil {
			return 0, err
		}
	}

	w.mu.Lock()
	pending := make([]byte, 0, len(w.leftover)+len(p))
	pending = append(pending, w.leftover...)
	pending = append(pending, p...)
	var lines [][]byte
	for {
		at := bytes.IndexByte(pending, '\n')
		if at < 0 {
			break
		}
		lines = append(lines, pending[:at])
		pending = pending[at+1:]
	}
	if len(pending) > maxLineBytes {
		pending = nil
	}
	w.leftover = append([]byte{}, pending...)
	w.mu.Unlock()

	for _, line := range lines {
		w.consume(line)
	}
	return len(p), nil
}

// keeps the line if it is a user-facing diagnostic, and ignores anything
// else: go run's own output, panics and plain text all land here too
func (w *Writer) consume(line []byte) {
	line = bytes.TrimSpace(line)
	if len(line) == 0 || line[0] != '{' || w.store == nil {
		return
	}
	var raw rawLog
	if err := json.Unmarshal(line, &raw); err != nil {
		return
	}
	if !raw.forUser() {
		return
	}
	w.store.Append(raw.toEntry(0))
}
