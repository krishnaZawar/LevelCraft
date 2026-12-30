package gamelog

// The builder splits its diagnostics across its two streams: stdout is the
// player's channel and stderr is the engine's. The editor is handed the
// stdout end, so everything arriving here is already meant for the user and
// nothing needs filtering by audience.

// metadata keys the builder's diagnostic logger writes
const (
	keyGameobjectID  = "gameobjectID"
	keyComponentName = "componentName"
	keySource        = "source"
	keyError         = "error"
)

// Entry is one user-facing log line, as the editor's console receives it.
type Entry struct {
	// Monotonic within a run, so the console can tell replayed entries from
	// new ones and drop anything it has already drawn.
	Seq           int64  `json:"seq"`
	Level         string `json:"level"`
	Timestamp     string `json:"timestamp"`
	Message       string `json:"message"`
	GameobjectID  string `json:"gameobjectId,omitempty"`
	ComponentName string `json:"componentName,omitempty"`
	Source        string `json:"source,omitempty"`
	Error         string `json:"error,omitempty"`
}

// the shape the builder emits, one JSON object per line
type rawLog struct {
	Level     string         `json:"level"`
	Timestamp string         `json:"timestamp"`
	Message   string         `json:"message"`
	Metadata  map[string]any `json:"metadata"`
}

func (r rawLog) metaString(key string) string {
	if value, ok := r.Metadata[key].(string); ok {
		return value
	}
	return ""
}

func (r rawLog) toEntry(seq int64) Entry {
	return Entry{
		Seq:           seq,
		Level:         r.Level,
		Timestamp:     r.Timestamp,
		Message:       r.Message,
		GameobjectID:  r.metaString(keyGameobjectID),
		ComponentName: r.metaString(keyComponentName),
		Source:        r.metaString(keySource),
		Error:         r.metaString(keyError),
	}
}
