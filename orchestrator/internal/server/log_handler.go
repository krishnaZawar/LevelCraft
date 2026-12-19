package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
)

// How often an idle stream writes a comment. A disconnected console is only
// noticed when a write fails, so without this a quiet run would hold the
// goroutine and its subscription open indefinitely. Also keeps intermediaries
// from closing a connection they think has gone idle.
var heartbeatInterval = 15 * time.Second

// HandleGameLogs streams the current run's user-facing logs to the editor as
// Server-Sent Events.
//
// Everything already buffered is replayed first, so a console opened partway
// through a run, or reopened after the panel was closed, still shows what it
// missed. New entries follow on the same connection.
func (h *GameHandler) HandleGameLogs(ctx *fiber.Ctx) error {
	ctx.Set(fiber.HeaderContentType, "text/event-stream")
	ctx.Set(fiber.HeaderCacheControl, "no-cache")
	ctx.Set(fiber.HeaderConnection, "keep-alive")

	store := h.controller.GameLogs()
	replay := store.Snapshot()
	entries, unsubscribe := store.Subscribe()

	ctx.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		defer unsubscribe()

		for _, entry := range replay {
			if !writeEvent(w, entry) {
				return
			}
		}
		// The editor can tell replay from live, so it knows the console is
		// caught up rather than still filling.
		if !writeNamedEvent(w, "ready", "{}") {
			return
		}

		heartbeat := time.NewTicker(heartbeatInterval)
		defer heartbeat.Stop()

		for {
			select {
			case entry, open := <-entries:
				if !open {
					return
				}
				if !writeEvent(w, entry) {
					return
				}
			case <-heartbeat.C:
				// a comment, ignored by the client, written only so a dead
				// connection surfaces as a failed flush
				if !writeRaw(w, ": keep-alive\n\n") {
					return
				}
			}
		}
	}))

	return nil
}

// writes one entry, reporting false once the client has gone away
func writeEvent(w *bufio.Writer, payload any) bool {
	data, err := json.Marshal(payload)
	if err != nil {
		return true // a single unencodable entry should not end the stream
	}
	return writeNamedEvent(w, "log", string(data))
}

func writeNamedEvent(w *bufio.Writer, name string, data string) bool {
	return writeRaw(w, fmt.Sprintf("event: %s\ndata: %s\n\n", name, data))
}

func writeRaw(w *bufio.Writer, payload string) bool {
	if _, err := w.WriteString(payload); err != nil {
		return false
	}
	// Flush fails once the editor disconnects, which is how this goroutine
	// learns to stop and release its subscription.
	return w.Flush() == nil
}
