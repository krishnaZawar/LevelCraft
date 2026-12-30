package logger

import (
	"os"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/utils/logger"
)

// Diagnostics are split across the two streams by who they are for, so the
// audience is carried by the channel itself rather than by a field someone
// downstream has to filter on.
//
//   - stdout is the player's channel. The editor reads it and shows it in
//     its console, so nothing internal may go here.
//   - stderr is ours. It stays in the terminal the application was started
//     from, which is where engine work happens.
type Logger struct {
	user      *logger.Logger
	developer *logger.Logger
}

// picks the stream a diagnostic belongs on. Anything not explicitly meant
// for the user is ours, so a missing audience cannot leak internals into
// somebody's game console.
func (ls *Logger) loggerFor(audience diagnostic.Audience) *logger.Logger {
	if audience == diagnostic.Audience_User {
		return ls.user
	}
	return ls.developer
}

// Handles the diagnostic data passed to it
// does not log anything if diagnostic passed is nil
func (ls *Logger) Handle(d *diagnostic.Diagnostic) {
	if d == nil {
		return
	}

	log := ls.loggerFor(d.Audience)

	var logEvent *logger.LogEvent
	switch d.Level {
	case diagnostic.Level_Info:
		logEvent = log.Info()
	case diagnostic.Level_Warn:
		logEvent = log.Warn()
	case diagnostic.Level_Error:
		logEvent = log.Error()
	default:
		return
	}

	if d.Audience != "" {
		logEvent = logEvent.WithMetadata("audience", d.Audience)
	}

	if d.GameobjectID != "" {
		logEvent = logEvent.WithMetadata("gameobjectID", d.GameobjectID)
	}

	if d.ComponentName != "" {
		logEvent = logEvent.WithMetadata("componentName", d.ComponentName)
	}

	if d.Source != "" {
		logEvent = logEvent.WithMetadata("source", d.Source)
	}

	if d.Err != nil {
		logEvent = logEvent.WithMetadata("error", d.Err.Error())
	}

	logEvent.Msg(d.Message)
}

var ls = &Logger{
	user:      logger.NewWithOutput(base.ServiceName, os.Stdout),
	developer: logger.NewWithOutput(base.ServiceName, os.Stderr),
}

func Get() *Logger {
	return ls
}

var _ diagnostic.DiagnosticHandler = &Logger{}
