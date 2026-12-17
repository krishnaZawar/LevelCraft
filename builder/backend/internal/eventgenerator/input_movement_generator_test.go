package eventgenerator

import (
	"encoding/json"
	"testing"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
	"github.com/krishnaZawar/LevelCraft/utils/input"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newGamestateManagerWithScene(t *testing.T) *gamestatemanager.GameStateManager {
	gamescene := &projectmanager.GameScene{
		Gameobjects: map[string]*gameobject.Gameobject{},
	}
	manager := gamestatemanager.NewGameStateManager()
	err := manager.LoadScene(gamescene)
	require.NoError(t, err)
	return manager
}

var inputMapping = &input.InputMapping{
	Keyboard: []input.InputData{
		{
			Name:  "KEY_A",
			Code:  1,
			Label: "A",
		},
		{
			Name:  "KEY_D",
			Code:  2,
			Label: "D",
		},
		{
			Name:  "KEY_S",
			Code:  3,
			Label: "S",
		},
		{
			Name:  "KEY_W",
			Code:  4,
			Label: "W",
		},
	},
}

var compRegistry = component.NewComponentRegistry(inputMapping)

func Test_InputEventGeneratorHandle(t *testing.T) {
	tests := []struct {
		name               string
		objID              string
		ctxObjID           string
		input              string
		comp               component.Component
		compData           json.RawMessage
		expectedEvents     []models.Event
		expectedDiagnostic *diagnostic.Diagnostic
	}{
		{
			name:           "component passed is nil",
			objID:          "123",
			ctxObjID:       "123",
			input:          "KEY_A",
			comp:           nil,
			compData:       json.RawMessage(`{}`),
			expectedEvents: nil,
			expectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_Developer,
				Source:   eventGenerator_InputMovementEventGenerator,
			},
		},
		{
			name:           "incompatible component type passed",
			objID:          "123",
			ctxObjID:       "123",
			input:          "KEY_A",
			comp:           component.NewTransform(100.0, 100.0, 100.0, 100.0),
			compData:       json.RawMessage(`{"x":100,"y":100,"w":100,"h":100}`),
			expectedEvents: nil,
			expectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_Developer,
				Source:   eventGenerator_InputMovementEventGenerator,
			},
		},
		{
			name:           "gameobject not found for context",
			objID:          "123",
			ctxObjID:       "321",
			input:          "KEY_A",
			comp:           component.NewInputMovement(inputMapping, 100.0),
			compData:       json.RawMessage(`{}`),
			expectedEvents: nil,
			expectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_Developer,
				Source:   eventGenerator_InputMovementEventGenerator,
			},
		},
		{
			name:     "valid gameobject state and eventCtx passed",
			objID:    "123",
			ctxObjID: "123",
			input:    "KEY_D",
			comp:     component.NewInputMovement(inputMapping, 100.0),
			compData: json.RawMessage(`{
				"speed": 100.0,
				"allowX": true,
				"leftKey": "KEY_A",
				"rightKey": "KEY_D"
			}`),
			expectedEvents: []models.Event{
				&event.MoveEvent{
					GameobjectID: "123",
					MoveX:        100.0,
					MoveY:        0.0,
				},
			},
			expectedDiagnostic: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gsm := newGamestateManagerWithScene(t)

			obj := gameobject.NewGameobjectWithID(tt.objID, compRegistry)

			if tt.comp != nil {
				err := tt.comp.BuildFromDetails(tt.compData)
				assert.Nil(t, err)
				err = obj.AddComponent(tt.comp)
				require.NoError(t, err)
			}

			_ = gsm.AddGameobject(obj)

			generator := NewInputMovementEventGenerator(gsm)

			eventCtx := EventGeneratorCtx{
				GameobjectID: tt.ctxObjID,
				Component:    tt.comp,
				InputKey:     tt.input,
			}

			events, diag := generator.GenerateEvents(eventCtx)
			assert.ElementsMatch(t, tt.expectedEvents, events)
			if tt.expectedDiagnostic != nil {
				assert.Equal(t, tt.expectedDiagnostic.Level, diag.Level)
				assert.Equal(t, tt.expectedDiagnostic.Audience, diag.Audience)
				assert.Equal(t, tt.expectedDiagnostic.Source, diag.Source)
			} else {
				assert.Nil(t, diag)
			}
		})
	}
}
