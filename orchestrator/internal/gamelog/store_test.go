package gamelog

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore(t *testing.T) {
	t.Run("numbers entries as they arrive", func(t *testing.T) {
		store := NewStore()
		for _, message := range []string{"one", "two"} {
			store.Append(Entry{Message: message})
		}
		entries := store.Snapshot()
		require.Len(t, entries, 2)
		assert.Equal(t, int64(1), entries[0].Seq)
		assert.Equal(t, int64(2), entries[1].Seq)
	})

	t.Run("a snapshot cannot be used to mutate the store", func(t *testing.T) {
		store := NewStore()
		store.Append(Entry{Message: "original"})
		snapshot := store.Snapshot()
		snapshot[0].Message = "tampered"
		assert.Equal(t, "original", store.Snapshot()[0].Message)
	})

	// a run that logs every frame would otherwise grow without bound
	t.Run("keeps only the most recent entries", func(t *testing.T) {
		store := NewStore()
		for i := range MaxEntries + 50 {
			store.Append(Entry{Message: string(rune('a' + i%26))})
		}
		entries := store.Snapshot()
		require.Len(t, entries, MaxEntries)
		assert.Equal(t, int64(51), entries[0].Seq, "the oldest 50 were dropped")
	})

	t.Run("reset empties the buffer and restarts numbering", func(t *testing.T) {
		store := NewStore()
		store.Append(Entry{Message: "from the last run"})
		store.Reset()
		assert.Empty(t, store.Snapshot())

		store.Append(Entry{Message: "from this run"})
		entries := store.Snapshot()
		require.Len(t, entries, 1)
		assert.Equal(t, int64(1), entries[0].Seq)
	})
}

func TestStoreSubscribers(t *testing.T) {
	t.Run("a subscriber receives what is appended after it joined", func(t *testing.T) {
		store := NewStore()
		store.Append(Entry{Message: "before"})
		entries, unsubscribe := store.Subscribe()
		defer unsubscribe()

		store.Append(Entry{Message: "after"})
		select {
		case got := <-entries:
			assert.Equal(t, "after", got.Message)
		case <-time.After(time.Second):
			t.Fatal("nothing delivered to the subscriber")
		}
	})

	t.Run("every subscriber receives the same entry", func(t *testing.T) {
		store := NewStore()
		first, stopFirst := store.Subscribe()
		second, stopSecond := store.Subscribe()
		defer stopFirst()
		defer stopSecond()

		store.Append(Entry{Message: "broadcast"})
		for _, ch := range []<-chan Entry{first, second} {
			select {
			case got := <-ch:
				assert.Equal(t, "broadcast", got.Message)
			case <-time.After(time.Second):
				t.Fatal("a subscriber missed the entry")
			}
		}
	})

	t.Run("unsubscribing stops delivery and closes the channel", func(t *testing.T) {
		store := NewStore()
		entries, unsubscribe := store.Subscribe()
		unsubscribe()
		store.Append(Entry{Message: "after unsubscribe"})

		_, open := <-entries
		assert.False(t, open, "the channel should be closed")
	})

	t.Run("unsubscribing twice is safe", func(t *testing.T) {
		store := NewStore()
		_, unsubscribe := store.Subscribe()
		unsubscribe()
		assert.NotPanics(t, unsubscribe)
	})

	// the builder's output must never block on a console that stopped reading
	t.Run("a subscriber that never reads does not stall appends", func(t *testing.T) {
		store := NewStore()
		_, unsubscribe := store.Subscribe()
		defer unsubscribe()

		done := make(chan struct{})
		go func() {
			for range 5000 {
				store.Append(Entry{Message: "flood"})
			}
			close(done)
		}()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("appending blocked on a slow subscriber")
		}
	})

	t.Run("appending and subscribing concurrently is safe", func(t *testing.T) {
		store := NewStore()
		var wg sync.WaitGroup
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 200 {
					store.Append(Entry{Message: "concurrent"})
				}
			}()
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, unsubscribe := store.Subscribe()
				store.Snapshot()
				unsubscribe()
			}()
		}
		wg.Wait()
		assert.Len(t, store.Snapshot(), 1600)
	})
}
