package gamelog

import (
	"bufio"
	"encoding/json"
	"io"
)

// a line longer than this is dropped rather than buffered, so a process
// writing without newlines cannot grow this without bound
const maxLineBytes = 64 * 1024

// Read consumes the builder's user-facing log stream, one JSON object per
// line, until it ends.
//
// This is the editor's own stdin: the orchestrator connects the builder's
// stdout to it when it spawns the run, and the bytes travel through that
// pipe rather than through either of them. Blocks, so callers run it on a
// goroutine for the life of the process.
//
// It survives whatever else lands on the stream. A run's `go run` chatter,
// a panic, a partial line at shutdown: anything that is not a log object is
// skipped rather than ending the reader, because the stream has to keep
// working for the next run.
func Read(r io.Reader, store *Store) {
	reader := bufio.NewReader(r)
	for {
		line, err := readLine(reader)
		if len(line) > 0 {
			consume(line, store)
		}
		if err != nil {
			return
		}
	}
}

// reads one line, discarding anything past maxLineBytes rather than holding
// it. Returns the line and any read error, which ends the stream.
func readLine(reader *bufio.Reader) ([]byte, error) {
	var line []byte
	for {
		chunk, isPrefix, err := reader.ReadLine()
		if len(line)+len(chunk) <= maxLineBytes {
			line = append(line, chunk...)
		} else {
			line = nil // too long to be a log line we care about
		}
		if err != nil {
			return line, err
		}
		if !isPrefix {
			return line, nil
		}
	}
}

func consume(line []byte, store *Store) {
	if len(line) == 0 || line[0] != '{' || store == nil {
		return
	}
	var raw rawLog
	if err := json.Unmarshal(line, &raw); err != nil {
		return
	}
	// A log object with no message is not something worth showing.
	if raw.Message == "" {
		return
	}
	store.Append(raw.toEntry(0))
}
