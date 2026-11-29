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
			log: logger.NewWithOutput(srvName, &buf),
		}

		ls.Handle(nil)
		assert.Empty(t, buf.String())
	})

	t.Run("invalid level is passed", func(t *testing.T) {
		var buf bytes.Buffer
		ls = &Logger{
			log: logger.NewWithOutput(srvName, &buf),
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
					log: logger.NewWithOutput(srvName, &buf),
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
