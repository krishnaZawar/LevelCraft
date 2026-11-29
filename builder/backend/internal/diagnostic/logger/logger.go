package logger

import (
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/utils/logger"
)

type Logger struct {
	log *logger.Logger
}

// Handles the diagnostic data passed to it
// does not log anything if diagnostic passed is nil
func (ls *Logger) Handle(d *diagnostic.Diagnostic) {
	if d == nil {
		return
	}

	var logEvent *logger.LogEvent
	switch d.Level {
	case diagnostic.Level_Info:
		logEvent = ls.log.Info()
	case diagnostic.Level_Warn:
		logEvent = ls.log.Warn()
	case diagnostic.Level_Error:
		logEvent = ls.log.Error()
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
	log: logger.New(base.ServiceName),
}

func Get() *Logger {
	return ls
}

var _ diagnostic.DiagnosticHandler = &Logger{}
