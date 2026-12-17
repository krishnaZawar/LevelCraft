package simulationhandler

import (
	"encoding/json"
	"testing"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	compbase "github.com/krishnaZawar/LevelCraft/utils/component/base"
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

var compRegistry = component.NewComponentRegistry(&input.InputMapping{})

func Test_ObjectFollowSimulationHandler(t *testing.T) {
	dt := 1.0
	// comp is added explicitly to the follower to link the component to it
	// follower details never hold the objectFollow component here, that is injected
	tests := []struct {
		name               string
		comp               component.Component
		followerID         string
		followerObjDetails gameobject.GameobjectDetails
		targetObjDetails   gameobject.GameobjectDetails
		expectedDiagnostic *diagnostic.Diagnostic
		expectedEvents     []models.Event
	}{
		{
			name:       "nil component passed",
			comp:       nil,
			followerID: "follower",
			followerObjDetails: gameobject.GameobjectDetails{
				Id: "follower",
			},
			targetObjDetails: gameobject.GameobjectDetails{
				Id: "target",
			},
			expectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_Developer,
				Source:   simulationHandler_ObjectFollowSimulator,
			},
			expectedEvents: nil,
		},
		{
			name:       "invalid component passed",
			comp:       component.NewColor(10, 10, 10, 10),
			followerID: "follower",
			followerObjDetails: gameobject.GameobjectDetails{
				Id: "follower",
			},
			targetObjDetails: gameobject.GameobjectDetails{
				Id: "target",
			},
			expectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_Developer,
				Source:   simulationHandler_ObjectFollowSimulator,
			},
			expectedEvents: nil,
		},
		{
			name:       "follower not found",
			comp:       component.NewObjectFollow(100, "target", 10),
			followerID: "non-existent",
			followerObjDetails: gameobject.GameobjectDetails{
				Id: "follower",
			},
			targetObjDetails: gameobject.GameobjectDetails{
				Id: "target",
			},
			expectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_Developer,
				Source:   simulationHandler_ObjectFollowSimulator,
			},
			expectedEvents: nil,
		},
		{
			name:       "target not found",
			comp:       component.NewObjectFollow(100, "non-existent", 10),
			followerID: "follower",
			followerObjDetails: gameobject.GameobjectDetails{
				Id: "follower",
			},
			targetObjDetails: gameobject.GameobjectDetails{
				Id: "target",
			},
			expectedDiagnostic: nil,
			expectedEvents:     []models.Event{},
		},
		{
			name:       "follower transform does not exist",
			comp:       component.NewObjectFollow(100, "target", 10),
			followerID: "follower",
			followerObjDetails: gameobject.GameobjectDetails{
				Id: "follower",
			},
			targetObjDetails: gameobject.GameobjectDetails{
				Id: "target",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_Transform,
						Data: json.RawMessage(`{
							"x": 100,
							"y": 100,
							"w": 100,
							"h": 100
						}`),
					},
				},
			},
			expectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_User,
				Source:   simulationHandler_ObjectFollowSimulator,
			},
			expectedEvents: nil,
		},
		{
			name:       "target transform does not exist",
			comp:       component.NewObjectFollow(100, "target", 10),
			followerID: "follower",
			followerObjDetails: gameobject.GameobjectDetails{
				Id: "follower",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_Transform,
						Data: json.RawMessage(`{
							"x": 100,
							"y": 100,
							"w": 100,
							"h": 100
						}`),
					},
				},
			},
			targetObjDetails: gameobject.GameobjectDetails{
				Id: "target",
			},
			expectedDiagnostic: &diagnostic.Diagnostic{
				Level:    diagnostic.Level_Error,
				Audience: diagnostic.Audience_User,
				Source:   simulationHandler_ObjectFollowSimulator,
			},
			expectedEvents: nil,
		},
		{
			name:       "distance less than stopDistance",
			comp:       component.NewObjectFollow(100, "target", 200),
			followerID: "follower",
			followerObjDetails: gameobject.GameobjectDetails{
				Id: "follower",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_Transform,
						Data: json.RawMessage(`{
							"x": 100,
							"y": 100,
							"w": 100,
							"h": 100
						}`),
					},
				},
			},
			targetObjDetails: gameobject.GameobjectDetails{
				Id: "target",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_Transform,
						Data: json.RawMessage(`{
							"x": 150,
							"y": 150,
							"w": 100,
							"h": 100
						}`),
					},
				},
			},
			expectedDiagnostic: nil,
			expectedEvents:     []models.Event{},
		},
		{
			name:       "generate valid events for movement",
			comp:       component.NewObjectFollow(100, "target", 20),
			followerID: "follower",
			followerObjDetails: gameobject.GameobjectDetails{
				Id: "follower",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_Transform,
						Data: json.RawMessage(`{
							"x": 100,
							"y": 100,
							"w": 100,
							"h": 100
						}`),
					},
				},
			},
			targetObjDetails: gameobject.GameobjectDetails{
				Id: "target",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_Transform,
						Data: json.RawMessage(`{
							"x": 200,
							"y": 200,
							"w": 100,
							"h": 100
						}`),
					},
				},
			},
			expectedDiagnostic: nil,
			expectedEvents: []models.Event{
				&event.MoveEvent{
					GameobjectID: "follower",
					MoveX:        100,
					MoveY:        100,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gsm := newGamestateManagerWithScene(t)

			follower := gameobject.NewGameobjectWithID(tt.followerObjDetails.Id, compRegistry)
			err := follower.BuildFromDetails(tt.followerObjDetails)
			assert.Nil(t, err)
			_ = follower.AddComponent(tt.comp)

			target := gameobject.NewGameobjectWithID(tt.targetObjDetails.Id, compRegistry)
			err = target.BuildFromDetails(tt.targetObjDetails)
			assert.Nil(t, err)

			_ = gsm.AddGameobject(follower)
			_ = gsm.AddGameobject(target)

			simulator := NewObjectFollowSimulator(gsm)
			simulationCtx := SimulatorCtx{
				GameobjectID: tt.followerID,
				Component:    tt.comp,
				Dt:           dt,
			}

			evts, diag := simulator.Simulate(simulationCtx)
			if tt.expectedDiagnostic != nil {
				assert.Equal(t, tt.expectedDiagnostic.Level, diag.Level)
				assert.Equal(t, tt.expectedDiagnostic.Audience, diag.Audience)
				assert.Equal(t, tt.expectedDiagnostic.Source, diag.Source)
			} else {
				assert.Nil(t, diag)
			}
			assert.ElementsMatch(t, tt.expectedEvents, evts)
		})
	}
}
