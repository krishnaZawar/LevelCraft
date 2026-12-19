package gamelog

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func userLog(message string) string {
	return `{"level":"info","timestamp":"2026-01-01T00:00:00Z","service":"builder",` +
		`"metadata":{"audience":"user","gameobjectID":"obj1","componentName":"Transform",` +
		`"source":"simulator"},"message":"` + message + `"}`
}

func developerLog(message string) string {
	return `{"level":"debug","timestamp":"2026-01-01T00:00:00Z","service":"builder",` +
		`"metadata":{"audience":"developer"},"message":"` + message + `"}`
}

func TestWriterKeepsOnlyUserLogs(t *testing.T) {
	t.Run("a user log is captured in full", func(t *testing.T) {
		store := NewStore()
		writer := NewWriter(nil, store)
		_, err := writer.Write([]byte(userLog("missing Transform") + "\n"))
		require.NoError(t, err)

		entries := store.Snapshot()
		require.Len(t, entries, 1)
		assert.Equal(t, "missing Transform", entries[0].Message)
		assert.Equal(t, "info", entries[0].Level)
		assert.Equal(t, "obj1", entries[0].GameobjectID)
		assert.Equal(t, "Transform", entries[0].ComponentName)
		assert.Equal(t, "simulator", entries[0].Source)
		assert.Equal(t, int64(1), entries[0].Seq)
	})

	t.Run("developer logs are not captured", func(t *testing.T) {
		store := NewStore()
		writer := NewWriter(nil, store)
		_, err := writer.Write([]byte(developerLog("tick") + "\n"))
		require.NoError(t, err)
		assert.Empty(t, store.Snapshot())
	})

	t.Run("a log with no audience is not captured", func(t *testing.T) {
		store := NewStore()
		writer := NewWriter(nil, store)
		_, err := writer.Write([]byte(`{"level":"info","message":"plain"}` + "\n"))
		require.NoError(t, err)
		assert.Empty(t, store.Snapshot())
	})

	// go run's own chatter, panics and anything else non-JSON lands here too
	t.Run("output that is not a log is ignored", func(t *testing.T) {
		store := NewStore()
		writer := NewWriter(nil, store)
		_, err := writer.Write([]byte("go: downloading something\npanic: boom\n{not json}\n"))
		require.NoError(t, err)
		assert.Empty(t, store.Snapshot())
	})

	t.Run("everything still reaches the terminal", func(t *testing.T) {
		var terminal bytes.Buffer
		writer := NewWriter(&terminal, NewStore())
		both := developerLog("internal") + "\n" + userLog("visible") + "\n"
		_, err := writer.Write([]byte(both))
		require.NoError(t, err)
		assert.Equal(t, both, terminal.String(), "developer logs must not be swallowed")
	})
}

// stdout arrives in whatever chunks the pipe decides on, so a log can be
// split across writes, and several can arrive in one
func TestWriterHandlesChunkedOutput(t *testing.T) {
	t.Run("a log split across writes is still captured once", func(t *testing.T) {
		store := NewStore()
		writer := NewWriter(nil, store)
		line := userLog("split message") + "\n"
		_, err := writer.Write([]byte(line[:30]))
		require.NoError(t, err)
		assert.Empty(t, store.Snapshot(), "nothing until the newline arrives")

		_, err = writer.Write([]byte(line[30:]))
		require.NoError(t, err)
		entries := store.Snapshot()
		require.Len(t, entries, 1)
		assert.Equal(t, "split message", entries[0].Message)
	})

	t.Run("several logs in one write are all captured", func(t *testing.T) {
		store := NewStore()
		writer := NewWriter(nil, store)
		_, err := writer.Write([]byte(userLog("one") + "\n" + userLog("two") + "\n" + userLog("three") + "\n"))
		require.NoError(t, err)

		entries := store.Snapshot()
		require.Len(t, entries, 3)
		assert.Equal(t, []string{"one", "two", "three"},
			[]string{entries[0].Message, entries[1].Message, entries[2].Message})
		assert.Equal(t, []int64{1, 2, 3}, []int64{entries[0].Seq, entries[1].Seq, entries[2].Seq})
	})

	t.Run("a trailing line with no newline is not captured yet", func(t *testing.T) {
		store := NewStore()
		writer := NewWriter(nil, store)
		_, err := writer.Write([]byte(userLog("incomplete")))
		require.NoError(t, err)
		assert.Empty(t, store.Snapshot())
	})

	// otherwise a process writing without newlines would grow this forever
	t.Run("an oversized partial line is dropped rather than buffered", func(t *testing.T) {
		store := NewStore()
		writer := NewWriter(nil, store)
		_, err := writer.Write(bytes.Repeat([]byte("x"), maxLineBytes+10))
		require.NoError(t, err)
		writer.mu.Lock()
		held := len(writer.leftover)
		writer.mu.Unlock()
		assert.Zero(t, held)
	})

	t.Run("reports the full length it was given", func(t *testing.T) {
		writer := NewWriter(nil, NewStore())
		payload := []byte(strings.Repeat("a", 100))
		n, err := writer.Write(payload)
		require.NoError(t, err)
		assert.Equal(t, len(payload), n)
	})
}
