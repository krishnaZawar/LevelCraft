package gamelog

// Audience marks who a builder diagnostic was written for. Only the user's
// own logs are kept for the editor; the developer ones stay in the terminal.
const audienceUser = "user"

// metadata keys the builder's diagnostic logger writes
const (
	keyAudience      = "audience"
	keyGameobjectID  = "gameobjectID"
	keyComponentName = "componentName"
	keySource        = "source"
	keyError         = "error"
)

// Entry is one user-facing log line, as the editor's console receives it.
type Entry struct {
	// Monotonic within a run, so the editor can tell replayed entries from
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

// reports whether this log was written for the user rather than for us
func (r rawLog) forUser() bool {
	return r.metaString(keyAudience) == audienceUser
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
