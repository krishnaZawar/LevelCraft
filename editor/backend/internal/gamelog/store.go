package gamelog

import "sync"

// how many entries one run keeps. A run that logs every frame would grow
// without bound otherwise, and the console only ever shows a recent window.
const MaxEntries = 2000

// Store holds the user-facing logs of the current run and fans new ones out
// to whoever is listening. Safe for concurrent use: the builder's output is
// read on its own goroutine while the editor subscribes from a request.
type Store struct {
	mu          sync.RWMutex
	entries     []Entry
	seq         int64
	subscribers map[int]chan Entry
	nextSub     int
}

func NewStore() *Store {
	return &Store{
		entries:     []Entry{},
		subscribers: map[int]chan Entry{},
	}
}

// Append records a log and hands it to every subscriber.
func (s *Store) Append(entry Entry) {
	// The fan-out happens under the lock. Sends are non-blocking, so holding
	// it stays cheap, and it is what stops a subscriber being closed by
	// unsubscribe between being listed here and being sent to.
	s.mu.Lock()
	defer s.mu.Unlock()

	s.seq++
	entry.Seq = s.seq
	s.entries = append(s.entries, entry)
	if len(s.entries) > MaxEntries {
		s.entries = append([]Entry{}, s.entries[len(s.entries)-MaxEntries:]...)
	}

	for _, ch := range s.subscribers {
		// A console that cannot keep up loses the newest line rather than
		// stalling the builder's output, which shares this goroutine.
		select {
		case ch <- entry:
		default:
		}
	}
}

// Snapshot returns everything held right now, for replaying to a console
// that connected partway through a run.
func (s *Store) Snapshot() []Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Entry{}, s.entries...)
}

// Reset clears the buffer at the start of a run, so one run's logs never
// appear under the next. Subscribers stay connected.
func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = []Entry{}
	s.seq = 0
}

// Subscribe returns a channel of entries appended from now on, and a
// function that stops the subscription and releases the channel.
func (s *Store) Subscribe() (<-chan Entry, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.nextSub
	s.nextSub++
	ch := make(chan Entry, 256)
	s.subscribers[id] = ch
	return ch, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if existing, ok := s.subscribers[id]; ok {
			delete(s.subscribers, id)
			close(existing)
		}
	}
}

// The run's logs are process-wide: one stdin, one console. Kept here so the
// reader goroutine and the request handlers address the same buffer without
// threading it through the router.
var current = NewStore()

func Get() *Store {
	return current
}
