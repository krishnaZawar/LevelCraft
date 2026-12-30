package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/utils/logger"
	"github.com/stretchr/testify/assert"
)

type testLogEntry struct {
	Level       string                 `json:"level"`
	Timestamp   string                 `json:"timestamp"`
	ServiceName string                 `json:"service"`
	Metadata    testDiagnosticMetadata `json:"metadata,omitempty"`
	Message     string                 `json:"message"`
}

type testDiagnosticMetadata struct {
	Audience string `json:"audience"`
	Source   string `json:"source"`

	GameobjectID  string `json:"gameobjectID"`
	ComponentName string `json:"componentName"`

	Err string `json:"error"`
}

func Test_Handle(t *testing.T) {
	srvName := "test-srv"
	t.Run("diagnostic passed is nil", func(t *testing.T) {
		var buf bytes.Buffer
		ls = &Logger{
			user:      logger.NewWithOutput(srvName, &buf),
			developer: logger.NewWithOutput(srvName, &buf),
		}

		ls.Handle(nil)
		assert.Empty(t, buf.String())
	})

	t.Run("invalid level is passed", func(t *testing.T) {
		var buf bytes.Buffer
		ls = &Logger{
			user:      logger.NewWithOutput(srvName, &buf),
			developer: logger.NewWithOutput(srvName, &buf),
		}

		ls.Handle(&diagnostic.Diagnostic{
			Level: diagnostic.Level("invalid"),
		})
		assert.Empty(t, buf.String())
	})

	t.Run("non empty diagnostic is passed", func(t *testing.T) {
		const (
			levelInfo  = "info"
			levelWarn  = "warn"
			levelError = "error"
		)
		tests := []struct {
			name             string
			passedDiagnostic *diagnostic.Diagnostic
			expectedLogEntry *testLogEntry
		}{
			{
				name: "info log",
				passedDiagnostic: &diagnostic.Diagnostic{
					Level: diagnostic.Level_Info,
				},
				expectedLogEntry: &testLogEntry{
					Level: levelInfo,
				},
			},
			{
				name: "warn log",
				passedDiagnostic: &diagnostic.Diagnostic{
					Level: diagnostic.Level_Warn,
				},
				expectedLogEntry: &testLogEntry{
					Level: levelWarn,
				},
			},
			{
				name: "error log",
				passedDiagnostic: &diagnostic.Diagnostic{
					Level: diagnostic.Level_Error,
				},
				expectedLogEntry: &testLogEntry{
					Level: levelError,
				},
			},
			{
				name: "only message passed",
				passedDiagnostic: &diagnostic.Diagnostic{
					Level:   diagnostic.Level_Info,
					Message: "message",
				},
				expectedLogEntry: &testLogEntry{
					Level:   levelInfo,
					Message: "message",
				},
			},
			{
				name: "only audience passed",
				passedDiagnostic: &diagnostic.Diagnostic{
					Level:    diagnostic.Level_Info,
					Audience: diagnostic.Audience("aud"),
				},
				expectedLogEntry: &testLogEntry{
					Level: levelInfo,
					Metadata: testDiagnosticMetadata{
						Audience: "aud",
					},
				},
			},
			{
				name: "only gameobjectID passed",
				passedDiagnostic: &diagnostic.Diagnostic{
					Level:        diagnostic.Level_Info,
					GameobjectID: "obj123",
				},
				expectedLogEntry: &testLogEntry{
					Level: levelInfo,
					Metadata: testDiagnosticMetadata{
						GameobjectID: "obj123",
					},
				},
			},
			{
				name: "only componentName passed",
				passedDiagnostic: &diagnostic.Diagnostic{
					Level:         diagnostic.Level_Info,
					ComponentName: "comp",
				},
				expectedLogEntry: &testLogEntry{
					Level: levelInfo,
					Metadata: testDiagnosticMetadata{
						ComponentName: "comp",
					},
				},
			},
			{
				name: "only source passed",
				passedDiagnostic: &diagnostic.Diagnostic{
					Level:  diagnostic.Level_Info,
					Source: "source",
				},
				expectedLogEntry: &testLogEntry{
					Level: levelInfo,
					Metadata: testDiagnosticMetadata{
						Source: "source",
					},
				},
			},
			{
				name: "only error passed",
				passedDiagnostic: &diagnostic.Diagnostic{
					Level: diagnostic.Level_Info,
					Err:   errors.New("error"),
				},
				expectedLogEntry: &testLogEntry{
					Level: levelInfo,
					Metadata: testDiagnosticMetadata{
						Err: "error",
					},
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var buf bytes.Buffer
				ls := &Logger{
					user:      logger.NewWithOutput(srvName, &buf),
					developer: logger.NewWithOutput(srvName, &buf),
				}
				ls.Handle(tt.passedDiagnostic)

				fmt.Print(buf.String())

				var foundLogEnty testLogEntry
				err := json.Unmarshal(buf.Bytes(), &foundLogEnty)
				assert.Nil(t, err)

				assert.Equal(t, tt.expectedLogEntry.Level, foundLogEnty.Level)
				assert.Equal(t, tt.expectedLogEntry.Message, foundLogEnty.Message)
				assert.Equal(t, tt.expectedLogEntry.Metadata, foundLogEnty.Metadata)
			})
		}
	})
}

// The editor reads the builder's stdout and shows it to whoever is making
// the game, so what lands on which stream is the whole of the audience
// contract: nothing internal may reach stdout.
func Test_HandleSplitsStreamsByAudience(t *testing.T) {
	const srvName = "test-srv"

	handle := func(d *diagnostic.Diagnostic) (string, string) {
		var user, developer bytes.Buffer
		split := &Logger{
			user:      logger.NewWithOutput(srvName, &user),
			developer: logger.NewWithOutput(srvName, &developer),
		}
		split.Handle(d)
		return user.String(), developer.String()
	}

	t.Run("a user diagnostic goes to stdout alone", func(t *testing.T) {
		user, developer := handle(
			diagnostic.NewDiagnostic(diagnostic.Level_Warn, "no Health to damage").
				ForAudience(diagnostic.Audience_User),
		)
		assert.Contains(t, user, "no Health to damage")
		assert.Empty(t, developer)
	})

	t.Run("a developer diagnostic goes to stderr alone", func(t *testing.T) {
		user, developer := handle(
			diagnostic.NewDiagnostic(diagnostic.Level_Error, "websocket write failed").
				ForAudience(diagnostic.Audience_Developer),
		)
		assert.Contains(t, developer, "websocket write failed")
		assert.Empty(t, user, "internal detail must not reach the player's console")
	})

	// Forgetting the audience should fail closed, towards us, rather than
	// putting engine internals in somebody's game console.
	t.Run("a diagnostic with no audience goes to stderr", func(t *testing.T) {
		user, developer := handle(diagnostic.NewDiagnostic(diagnostic.Level_Info, "untagged"))
		assert.Contains(t, developer, "untagged")
		assert.Empty(t, user)
	})

	t.Run("an unknown audience goes to stderr", func(t *testing.T) {
		user, developer := handle(
			diagnostic.NewDiagnostic(diagnostic.Level_Info, "odd audience").
				ForAudience(diagnostic.Audience("someone-else")),
		)
		assert.Contains(t, developer, "odd audience")
		assert.Empty(t, user)
	})

	t.Run("every level reaches the user stream", func(t *testing.T) {
		for _, level := range []diagnostic.Level{
			diagnostic.Level_Info, diagnostic.Level_Warn, diagnostic.Level_Error,
		} {
			user, developer := handle(
				diagnostic.NewDiagnostic(level, "for the player").
					ForAudience(diagnostic.Audience_User),
			)
			assert.Contains(t, user, string(level))
			assert.Empty(t, developer)
		}
	})
}
