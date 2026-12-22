package server

import (
	"bufio"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/krishnaZawar/LevelCraft/orchestrator/internal/gamelog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fiber's app.Test buffers the whole response, which never arrives for a
// stream, so these run against a real listener and read as it is written
func openLogStream(t *testing.T, controller GameController) *http.Response {
	t.Helper()
	// so a stream with nothing to say still notices the test disconnecting
	previous := heartbeatInterval
	heartbeatInterval = 50 * time.Millisecond
	t.Cleanup(func() { heartbeatInterval = previous })

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	app := newTestApp(controller)
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() { _ = app.Shutdown() })

	url := "http://" + listener.Addr().String() + "/game/logs"
	var resp *http.Response
	for range 50 {
		var req *http.Request
		req, err = http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
		require.NoError(t, err)
		resp, err = http.DefaultClient.Do(req)
		if err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

// reads server-sent events off the response until wanted have arrived or the
// stream ends, returning the decoded log entries
func readEntries(t *testing.T, body *bufio.Reader, wanted int) []gamelog.Entry {
	t.Helper()
	entries := []gamelog.Entry{}
	for len(entries) < wanted {
		line, err := body.ReadString('\n')
		if err != nil {
			return entries
		}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data: "))
		if payload == "{}" {
			continue // the ready marker
		}
		var entry gamelog.Entry
		require.NoError(t, json.Unmarshal([]byte(payload), &entry))
		entries = append(entries, entry)
	}
	return entries
}

func TestHandleGameLogs(t *testing.T) {
	t.Run("replays what the run has already logged", func(t *testing.T) {
		controller := &fakeController{logs: gamelog.NewStore()}
		controller.logs.Append(gamelog.Entry{Level: "warn", Message: "no Transform", GameobjectID: "obj1"})
		controller.logs.Append(gamelog.Entry{Level: "error", Message: "no Health"})

		resp := openLogStream(t, controller)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, resp.Header.Get(fiber.HeaderContentType), "text/event-stream")

		entries := readEntries(t, bufio.NewReader(resp.Body), 2)
		require.Len(t, entries, 2)
		assert.Equal(t, "no Transform", entries[0].Message)
		assert.Equal(t, "obj1", entries[0].GameobjectID)
		assert.Equal(t, "error", entries[1].Level)
	})

	t.Run("an empty run streams nothing but still opens", func(t *testing.T) {
		controller := &fakeController{logs: gamelog.NewStore()}
		resp := openLogStream(t, controller)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("sends a ready marker once the replay is done", func(t *testing.T) {
		controller := &fakeController{logs: gamelog.NewStore()}
		controller.logs.Append(gamelog.Entry{Message: "replayed"})
		body := bufio.NewReader(openLogStream(t, controller).Body)
		sawReady := false
		for range 20 {
			line, err := body.ReadString('\n')
			if err != nil {
				break
			}
			if strings.TrimSpace(line) == "event: ready" {
				sawReady = true
				break
			}
		}
		assert.True(t, sawReady, "the console needs to know when it is caught up")
	})

	t.Run("a log appended while connected is delivered", func(t *testing.T) {
		controller := &fakeController{logs: gamelog.NewStore()}
		resp := openLogStream(t, controller)
		go func() {
			time.Sleep(100 * time.Millisecond)
			controller.logs.Append(gamelog.Entry{Level: "info", Message: "live entry"})
		}()

		entries := readEntries(t, bufio.NewReader(resp.Body), 1)
		require.Len(t, entries, 1)
		assert.Equal(t, "live entry", entries[0].Message)
	})
}
