package eventhandler

import (
	"encoding/json"
	"testing"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	compbase "github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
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

func Test_OnCollisionDestroyHandler(t *testing.T) {
	t.Run("incompatible event type passed", func(t *testing.T) {
		handler := NewOnCollisionDestroyHandler(&gamestatemanager.GameStateManager{})
		evt := &mockEvent{
			mockGetEventName: func() string {
				return "MockEvent"
			},
		}

		evts, diag := handler.Handle(evt, 1)

		assert.Nil(t, evts)
		assert.Equal(t, diagnostic.Level_Error, diag.Level)
		assert.Equal(t, diagnostic.Audience_Developer, diag.Audience)
		assert.Equal(t, base.MsgExpectedEventTypeNotFound, diag.Message)
		assert.Equal(t, base.NewErrEventTypeMismatch(base.Event_CollisionOccuredEvent, evt.GetEventName()), diag.Err)
		assert.Equal(t, eventHandler_OnCollisionDestroyHandler, diag.Source)
	})

	t.Run("obj1 does not exist", func(t *testing.T) {
		nonExistentID := "non-existent-id"
		objID := "1234"
		obj := gameobject.NewGameobjectWithID(objID, compRegistry)

		gsm := newGamestateManagerWithScene(t)
		_ = gsm.AddGameobject(obj)

		handler := NewOnCollisionDestroyHandler(gsm)
		evt := &event.CollisionOccuredEvent{
			Obj1_ID: nonExistentID,
			Obj2_ID: objID,
		}

		evts, diag := handler.Handle(evt, 1.0)

		assert.Equal(t, []models.Event{}, evts)
		assert.Nil(t, diag)
	})
	t.Run("obj2 does not exist", func(t *testing.T) {
		nonExistentID := "non-existent-id"
		objID := "1234"
		obj := gameobject.NewGameobjectWithID(objID, compRegistry)

		gsm := newGamestateManagerWithScene(t)
		_ = gsm.AddGameobject(obj)

		handler := NewOnCollisionDestroyHandler(gsm)
		evt := &event.CollisionOccuredEvent{
			Obj1_ID: objID,
			Obj2_ID: nonExistentID,
		}

		evts, diag := handler.Handle(evt, 1.0)

		assert.Equal(t, []models.Event{}, evts)
		assert.Nil(t, diag)
	})

	/*
		table tests to check various deletion request possibilities
	*/
	tests := []struct {
		name string

		obj1_details gameobject.GameobjectDetails
		obj2_details gameobject.GameobjectDetails

		expectedEvts []models.Event
		expectedDiag *diagnostic.Diagnostic
	}{
		{
			name: "both do not have OnCollisionDestroy component",
			obj1_details: gameobject.GameobjectDetails{
				Id:         "obj1",
				Group:      "group1",
				Components: []component.ComponentDetails{},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:         "obj2",
				Group:      "group2",
				Components: []component.ComponentDetails{},
			},
			expectedEvts: []models.Event{},
			expectedDiag: nil,
		},
		{
			name: "only obj1 has onCollisionDestroy, obj2 group not linked",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": []
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:         "obj2",
				Group:      "group2",
				Components: []component.ComponentDetails{},
			},
			expectedEvts: []models.Event{},
			expectedDiag: nil,
		},
		{
			name: "only obj1 has onCollisionDestroy, obj2 group linked",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": ["group2"]
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:         "obj2",
				Group:      "group2",
				Components: []component.ComponentDetails{},
			},
			expectedEvts: []models.Event{
				&event.DestroyGameobjectEvent{
					ObjID: "obj2",
				},
			},
			expectedDiag: nil,
		},
		{
			name: "only obj2 has onCollisionDestroy, obj1 group not linked",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": []
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": []
						}`),
					},
				},
			},
			expectedEvts: []models.Event{},
			expectedDiag: nil,
		},
		{
			name: "only obj2 has onCollisionDestroy, obj1 group linked",
			obj1_details: gameobject.GameobjectDetails{
				Id:         "obj1",
				Group:      "group1",
				Components: []component.ComponentDetails{},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": ["group1"]
						}`),
					},
				},
			},
			expectedEvts: []models.Event{
				&event.DestroyGameobjectEvent{
					ObjID: "obj1",
				},
			},
			expectedDiag: nil,
		},
		{
			name: "both have onCollisionDestroy, no group linked",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": []
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": []
						}`),
					},
				},
			},
			expectedEvts: []models.Event{},
			expectedDiag: nil,
		},
		{
			name: "both have onCollisionDestroy, obj1 group linked to obj2",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": []
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": ["group1"]
						}`),
					},
				},
			},
			expectedEvts: []models.Event{
				&event.DestroyGameobjectEvent{
					ObjID: "obj1",
				},
			},
			expectedDiag: nil,
		},
		{
			name: "both have onCollisionDestroy, obj2 group linked to obj1",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": ["group2"]
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": []
						}`),
					},
				},
			},
			expectedEvts: []models.Event{
				&event.DestroyGameobjectEvent{
					ObjID: "obj2",
				},
			},
			expectedDiag: nil,
		},
		{
			name: "both have onCollisionDestroy, both groups linked to each other",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": ["group2"]
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDestroy,
						Data: json.RawMessage(`{
							"groups": ["group1"]
						}`),
					},
				},
			},
			expectedEvts: []models.Event{
				&event.DestroyGameobjectEvent{
					ObjID: "obj2",
				},
				&event.DestroyGameobjectEvent{
					ObjID: "obj1",
				},
			},
			expectedDiag: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gsm := newGamestateManagerWithScene(t)

			obj1 := gameobject.NewGameobjectWithID(tt.obj1_details.Id, compRegistry)
			err := obj1.BuildFromDetails(tt.obj1_details)
			require.NoError(t, err)

			obj2 := gameobject.NewGameobjectWithID(tt.obj2_details.Id, compRegistry)
			err = obj2.BuildFromDetails(tt.obj2_details)
			require.NoError(t, err)

			_ = gsm.AddGameobject(obj1)
			_ = gsm.AddGameobject(obj2)

			evt := &event.CollisionOccuredEvent{
				Obj1_ID: obj1.GetID(),
				Obj2_ID: obj2.GetID(),
			}

			handler := NewOnCollisionDestroyHandler(gsm)

			evts, diag := handler.Handle(evt, 1.0)

			if tt.expectedDiag != nil {
				assert.Equal(t, tt.expectedDiag.Level, diag.Level)
				assert.Equal(t, tt.expectedDiag.Audience, diag.Audience)
				assert.Equal(t, tt.expectedDiag.Source, diag.Source)
			} else {
				assert.Nil(t, diag)
			}
			assert.Equal(t, tt.expectedEvts, evts)
		})
	}
}

func Test_OnCollisionDamageHandler(t *testing.T) {
	t.Run("incompatible event type passed", func(t *testing.T) {
		handler := NewOnCollisionDamageHandler(&gamestatemanager.GameStateManager{})
		evt := &mockEvent{
			mockGetEventName: func() string {
				return "MockEvent"
			},
		}

		evts, diag := handler.Handle(evt, 1)

		assert.Nil(t, evts)
		assert.Equal(t, diagnostic.Level_Error, diag.Level)
		assert.Equal(t, diagnostic.Audience_Developer, diag.Audience)
		assert.Equal(t, base.MsgExpectedEventTypeNotFound, diag.Message)
		assert.Equal(t, base.NewErrEventTypeMismatch(base.Event_CollisionOccuredEvent, evt.GetEventName()), diag.Err)
		assert.Equal(t, eventHandler_OnCollisionDamageHandler, diag.Source)
	})
	t.Run("obj1 does not exist", func(t *testing.T) {
		nonExistentID := "non-existent-id"
		objID := "1234"
		obj := gameobject.NewGameobjectWithID(objID, compRegistry)

		gsm := newGamestateManagerWithScene(t)
		_ = gsm.AddGameobject(obj)

		handler := NewOnCollisionDamageHandler(gsm)
		evt := &event.CollisionOccuredEvent{
			Obj1_ID: nonExistentID,
			Obj2_ID: objID,
		}

		evts, diag := handler.Handle(evt, 1.0)

		assert.Equal(t, []models.Event{}, evts)
		assert.Nil(t, diag)
	})
	t.Run("obj2 does not exist", func(t *testing.T) {
		nonExistentID := "non-existent-id"
		objID := "1234"
		obj := gameobject.NewGameobjectWithID(objID, compRegistry)

		gsm := newGamestateManagerWithScene(t)
		_ = gsm.AddGameobject(obj)

		handler := NewOnCollisionDamageHandler(gsm)
		evt := &event.CollisionOccuredEvent{
			Obj1_ID: objID,
			Obj2_ID: nonExistentID,
		}

		evts, diag := handler.Handle(evt, 1.0)

		assert.Equal(t, []models.Event{}, evts)
		assert.Nil(t, diag)
	})

	/*
		table tests to check various damage request possibilities
	*/
	tests := []struct {
		name string

		obj1_details gameobject.GameobjectDetails
		obj2_details gameobject.GameobjectDetails

		expectedEvts []models.Event
		expectedDiag *diagnostic.Diagnostic
	}{
		{
			name: "both do not have OnCollisionDamage component",
			obj1_details: gameobject.GameobjectDetails{
				Id:         "obj1",
				Group:      "group1",
				Components: []component.ComponentDetails{},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:         "obj2",
				Group:      "group2",
				Components: []component.ComponentDetails{},
			},
			expectedEvts: []models.Event{},
			expectedDiag: nil,
		},
		{
			name: "only obj1 has onCollisionDamage, obj2 group not linked",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": []
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:         "obj2",
				Group:      "group2",
				Components: []component.ComponentDetails{},
			},
			expectedEvts: []models.Event{},
			expectedDiag: nil,
		},
		{
			name: "only obj1 has onCollisionDamage, obj2 group linked",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": [
								{
									"groupName": "group2",
									"damage": 10,
									"coolDownMs": 100
								}
							]
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:         "obj2",
				Group:      "group2",
				Components: []component.ComponentDetails{},
			},
			expectedEvts: []models.Event{
				&event.DamageEvent{
					ObjectID: "obj2",
					Damage:   10,
				},
			},
			expectedDiag: nil,
		},
		{
			name: "only obj2 has onCollisionDamage, obj1 group not linked",
			obj1_details: gameobject.GameobjectDetails{
				Id:         "obj1",
				Group:      "group1",
				Components: []component.ComponentDetails{},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": []
						}`),
					},
				},
			},
			expectedEvts: []models.Event{},
			expectedDiag: nil,
		},
		{
			name: "only obj1 has onCollisionDamage, obj2 group linked",
			obj1_details: gameobject.GameobjectDetails{
				Id:         "obj1",
				Group:      "group1",
				Components: []component.ComponentDetails{},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": [
								{
									"groupName": "group1",
									"damage": 10,
									"coolDownMs": 100
								}
							]
						}`),
					},
				},
			},
			expectedEvts: []models.Event{
				&event.DamageEvent{
					ObjectID: "obj1",
					Damage:   10,
				},
			},
			expectedDiag: nil,
		},
		{
			name: "both have onCollisionDamage, no group linked",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": []
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": []
						}`),
					},
				},
			},
			expectedEvts: []models.Event{},
			expectedDiag: nil,
		},
		{
			name: "both have onCollisionDamage, obj1 group linked to obj2",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": []
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": [
								{
									"groupName": "group1",
									"damage": 10,
									"coolDownMs": 100
								}
							]
						}`),
					},
				},
			},
			expectedEvts: []models.Event{
				&event.DamageEvent{
					ObjectID: "obj1",
					Damage:   10,
				},
			},
			expectedDiag: nil,
		},
		{
			name: "both have onCollisionDamage, obj2 group linked to obj1",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": [
								{
									"groupName": "group2",
									"damage": 10,
									"coolDownMs": 100
								}
							]
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": []
						}`),
					},
				},
			},
			expectedEvts: []models.Event{
				&event.DamageEvent{
					ObjectID: "obj2",
					Damage:   10,
				},
			},
			expectedDiag: nil,
		},
		{
			name: "both have onCollisionDamage, both groups linked to each other",
			obj1_details: gameobject.GameobjectDetails{
				Id:    "obj1",
				Group: "group1",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": [
								{
									"groupName": "group2",
									"damage": 10,
									"coolDownMs": 100
								}
							]
						}`),
					},
				},
			},
			obj2_details: gameobject.GameobjectDetails{
				Id:    "obj2",
				Group: "group2",
				Components: []component.ComponentDetails{
					{
						Name: compbase.ComponentName_OnCollisionDamage,
						Data: json.RawMessage(`{
							"configs": [
								{
									"groupName": "group1",
									"damage": 10,
									"coolDownMs": 100
								}
							]
						}`),
					},
				},
			},
			expectedEvts: []models.Event{
				&event.DamageEvent{
					ObjectID: "obj2",
					Damage:   10,
				},
				&event.DamageEvent{
					ObjectID: "obj1",
					Damage:   10,
				},
			},
			expectedDiag: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gsm := newGamestateManagerWithScene(t)

			obj1 := gameobject.NewGameobjectWithID(tt.obj1_details.Id, compRegistry)
			err := obj1.BuildFromDetails(tt.obj1_details)
			require.NoError(t, err)

			obj2 := gameobject.NewGameobjectWithID(tt.obj2_details.Id, compRegistry)
			err = obj2.BuildFromDetails(tt.obj2_details)
			require.NoError(t, err)

			_ = gsm.AddGameobject(obj1)
			_ = gsm.AddGameobject(obj2)

			evt := &event.CollisionOccuredEvent{
				Obj1_ID: obj1.GetID(),
				Obj2_ID: obj2.GetID(),
			}

			handler := NewOnCollisionDamageHandler(gsm)

			evts, diag := handler.Handle(evt, 1.0)

			if tt.expectedDiag != nil {
				assert.Equal(t, tt.expectedDiag.Level, diag.Level)
				assert.Equal(t, tt.expectedDiag.Audience, diag.Audience)
				assert.Equal(t, tt.expectedDiag.Source, diag.Source)
			} else {
				assert.Nil(t, diag)
			}
			assert.Equal(t, tt.expectedEvts, evts)
		})
	}
}
