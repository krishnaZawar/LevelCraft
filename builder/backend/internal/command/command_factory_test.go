package command

import (
	"encoding/json"
	"testing"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/controlmanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/inputmanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/stretchr/testify/assert"
)

func Test_CommandFactory(t *testing.T) {
	inputManager := &inputmanager.InputManager{}
	controlManager := &controlmanager.ControlManager{}
	tests := []struct {
		name               string
		factory            models.CommandFactory
		data               json.RawMessage
		ExpectedDiagnostic *diagnostic.Diagnostic
		ExpectedValue      models.Command
	}{
		{
			name:    "KeyDownCommandFactoryTest valid marshal",
			factory: NewKeyDownCommandFactory(inputManager),
			data: json.RawMessage(`{
				"keyName": "KEY_A"
			}`),
			ExpectedDiagnostic: nil,
			ExpectedValue: &KeyDownCommand{
				inputManager: inputManager,
				KeyName:      "KEY_A",
			},
		},
		{
			name:    "KeyDownCommandFactoryTest valid marshal wrong payload",
			factory: NewKeyDownCommandFactory(inputManager),
			data: json.RawMessage(`{
				"keyNam": "KEY_A"
			}`),
			ExpectedDiagnostic: nil,
			ExpectedValue: &KeyDownCommand{
				inputManager: inputManager,
			},
		},
		{
			name:    "KeyDownCommandFactoryTest invalid marshal",
			factory: NewKeyDownCommandFactory(inputManager),
			data: json.RawMessage(`{
				"keyNam": "KEY_A
			}`),
			ExpectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_Developer,
				Source:   factory_KeyDownCommandFactory,
			},
			ExpectedValue: nil,
		},
		{
			name:    "KeyUpCommandFactoryTest valid marshal",
			factory: NewKeyUpCommandFactory(inputManager),
			data: json.RawMessage(`{
				"keyName": "KEY_A"
			}`),
			ExpectedDiagnostic: nil,
			ExpectedValue: &KeyUpCommand{
				inputManager: inputManager,
				KeyName:      "KEY_A",
			},
		},
		{
			name:    "KeyUpCommandFactoryTest valid marshal wrong payload",
			factory: NewKeyUpCommandFactory(inputManager),
			data: json.RawMessage(`{
				"keyNam": "KEY_A"
			}`),
			ExpectedDiagnostic: nil,
			ExpectedValue: &KeyUpCommand{
				inputManager: inputManager,
			},
		},
		{
			name:    "KeyUpCommandFactoryTest invalid marshal",
			factory: NewKeyUpCommandFactory(inputManager),
			data: json.RawMessage(`{
				"keyNam": "KEY_A
			}`),
			ExpectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_Developer,
				Source:   factory_KeyUpCommandFactory,
			},
			ExpectedValue: nil,
		},
		{
			name:    "SetExecutionStateCommand valid marshal",
			factory: NewSetExecutionStateCommandFactory(controlManager),
			data: json.RawMessage(`{
				"executionState": "state"
			}`),
			ExpectedDiagnostic: nil,
			ExpectedValue: &SetExecutionStateCommand{
				controlManager: controlManager,
				ExecutionState: controlmanager.ExecutionState("state"),
			},
		},
		{
			name:    "SetExecutionStateCommand valid marshal wrong payload",
			factory: NewSetExecutionStateCommandFactory(controlManager),
			data: json.RawMessage(`{
				"executionStat": "KEY_A"
			}`),
			ExpectedDiagnostic: nil,
			ExpectedValue: &SetExecutionStateCommand{
				controlManager: controlManager,
			},
		},
		{
			name:    "SetExecutionStateCommand invalid marshal",
			factory: NewSetExecutionStateCommandFactory(controlManager),
			data: json.RawMessage(`{
				"executionState": "KEY_A
			}`),
			ExpectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_Developer,
				Source:   factory_SetExecutionStateCommandFactory,
			},
			ExpectedValue: nil,
		},
	}

	for _, tt := range tests {
		comm, diag := tt.factory.NewCommand(tt.data)
		if tt.ExpectedDiagnostic != nil {
			assert.Equal(t, tt.ExpectedDiagnostic.Level, diag.Level)
			assert.Equal(t, tt.ExpectedDiagnostic.Audience, diag.Audience)
			assert.Equal(t, tt.ExpectedDiagnostic.Source, diag.Source)
		} else {
			assert.Nil(t, diag)
		}
		assert.Equal(t, tt.ExpectedValue, comm)
	}
}
