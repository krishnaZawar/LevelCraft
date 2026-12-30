package gamelog

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func userLog(message string) string {
	return `{"level":"info","timestamp":"2026-01-01T00:00:00Z","service":"builder",` +
		`"metadata":{"audience":"user","gameobjectID":"obj1","componentName":"Transform",` +
		`"source":"simulator"},"message":"` + message + `"}`
}

// reads from r until it has at least want entries or the stream ends
func readInto(t *testing.T, input string) *Store {
	t.Helper()
	store := NewStore()
	Read(strings.NewReader(input), store)
	return store
}

func TestReadCapturesLogLines(t *testing.T) {
	t.Run("a log line is captured in full", func(t *testing.T) {
		entries := readInto(t, userLog("missing Transform")+"\n").Snapshot()
		require.Len(t, entries, 1)
		assert.Equal(t, "missing Transform", entries[0].Message)
		assert.Equal(t, "info", entries[0].Level)
		assert.Equal(t, "obj1", entries[0].GameobjectID)
		assert.Equal(t, "Transform", entries[0].ComponentName)
		assert.Equal(t, "simulator", entries[0].Source)
		assert.Equal(t, int64(1), entries[0].Seq)
	})

	t.Run("several lines are all captured, in order", func(t *testing.T) {
		entries := readInto(t, userLog("one")+"\n"+userLog("two")+"\n"+userLog("three")+"\n").Snapshot()
		require.Len(t, entries, 3)
		assert.Equal(t, []string{"one", "two", "three"},
			[]string{entries[0].Message, entries[1].Message, entries[2].Message})
		assert.Equal(t, []int64{1, 2, 3}, []int64{entries[0].Seq, entries[1].Seq, entries[2].Seq})
	})

	// The stream has to keep working for the next run, so nothing here may
	// end the reader.
	t.Run("output that is not a log object is skipped", func(t *testing.T) {
		noise := "go: downloading something\npanic: boom\n{not json}\n[]\n\n"
		store := readInto(t, noise+userLog("still read")+"\n")
		entries := store.Snapshot()
		require.Len(t, entries, 1)
		assert.Equal(t, "still read", entries[0].Message)
	})

	t.Run("a log object with no message is skipped", func(t *testing.T) {
		assert.Empty(t, readInto(t, `{"level":"info","metadata":{}}`+"\n").Snapshot())
	})

	t.Run("a final line with no newline is still captured", func(t *testing.T) {
		entries := readInto(t, userLog("no trailing newline")).Snapshot()
		require.Len(t, entries, 1)
		assert.Equal(t, "no trailing newline", entries[0].Message)
	})

	t.Run("an empty stream captures nothing", func(t *testing.T) {
		assert.Empty(t, readInto(t, "").Snapshot())
	})

	// Otherwise a process writing without newlines would grow this forever.
	t.Run("an oversized line is dropped, and reading continues", func(t *testing.T) {
		huge := strings.Repeat("x", maxLineBytes+1024)
		store := readInto(t, huge+"\n"+userLog("after the flood")+"\n")
		entries := store.Snapshot()
		require.Len(t, entries, 1)
		assert.Equal(t, "after the flood", entries[0].Message)
	})
}

func TestReadFollowsAStream(t *testing.T) {
	// stdin arrives in whatever pieces the pipe hands over, so a line can be
	// split across writes and the reader must wait for its newline
	t.Run("a line split across writes is captured once", func(t *testing.T) {
		pipeReader, pipeWriter := io.Pipe()
		store := NewStore()
		go Read(pipeReader, store)

		line := userLog("split message") + "\n"
		_, err := pipeWriter.Write([]byte(line[:30]))
		require.NoError(t, err)
		time.Sleep(50 * time.Millisecond)
		assert.Empty(t, store.Snapshot(), "nothing until the newline arrives")

		_, err = pipeWriter.Write([]byte(line[30:]))
		require.NoError(t, err)
		require.Eventually(t, func() bool { return len(store.Snapshot()) == 1 },
			time.Second, 10*time.Millisecond)
		assert.Equal(t, "split message", store.Snapshot()[0].Message)
		require.NoError(t, pipeWriter.Close())
	})

	t.Run("returns once the stream ends", func(t *testing.T) {
		done := make(chan struct{})
		go func() {
			Read(bytes.NewReader([]byte(userLog("last")+"\n")), NewStore())
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("the reader did not return at the end of the stream")
		}
	})
}
