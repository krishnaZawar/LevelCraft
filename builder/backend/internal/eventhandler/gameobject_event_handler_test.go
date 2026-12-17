package eventhandler

import (
	"testing"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_DestroyGameobjectHandler(t *testing.T) {
	t.Run("incompatible event type passed", func(t *testing.T) {
		handler := NewDestroyGameobjectEventHandler(&gamestatemanager.GameStateManager{})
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
		assert.Equal(t, base.NewErrEventTypeMismatch(base.Event_DestroyGameobjectEvent, evt.GetEventName()), diag.Err)
		assert.Equal(t, eventHandler_DestroyGameobjecEventHandler, diag.Source)
	})

	t.Run("gameobject does not exist", func(t *testing.T) {
		handler := NewDestroyGameobjectEventHandler(newGamestateManagerWithScene(t))

		objID := "1234"
		evt := &event.DestroyGameobjectEvent{
			ObjID: objID,
		}

		evts, diag := handler.Handle(evt, 1.0)

		assert.Equal(t, []models.Event{}, evts)
		assert.Nil(t, diag)
	})

	t.Run("gameobject exists", func(t *testing.T) {
		objID := "obj123"
		obj := gameobject.NewGameobjectWithID(objID, compRegistry)

		gsm := newGamestateManagerWithScene(t)
		err := gsm.AddGameobject(obj)
		require.NoError(t, err)

		handler := NewDestroyGameobjectEventHandler(gsm)

		evt := &event.DestroyGameobjectEvent{
			ObjID: objID,
		}

		evts, diag := handler.Handle(evt, 1.0)

		assert.Equal(t, []models.Event{}, evts)

		assert.Equal(t, diagnostic.Level_Info, diag.Level)
		assert.Equal(t, diagnostic.Audience_User, diag.Audience)
		assert.Equal(t, objID, diag.GameobjectID)
	})
}
