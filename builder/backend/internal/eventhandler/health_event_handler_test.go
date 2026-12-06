package eventhandler

import (
	"testing"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	compbase "github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_DamageEventHandler(t *testing.T) {
	t.Run("incompatible event type passed", func(t *testing.T) {
		handler := NewDamageEventHandler(&gamestatemanager.GameStateManager{})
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
		assert.Equal(t, base.NewErrEventTypeMismatch(base.Event_DamageEvent, evt.GetEventName()), diag.Err)
		assert.Equal(t, eventHandler_DamageEventHandler, diag.Source)
	})

	t.Run("gameobject does not exist", func(t *testing.T) {
		handler := NewDamageEventHandler(&gamestatemanager.GameStateManager{})

		objID := "1234"
		evt := &event.DamageEvent{
			ObjectID: objID,
			Damage:   10,
		}

		evts, diag := handler.Handle(evt, 1)

		assert.Equal(t, []models.Event{}, evts)
		assert.Nil(t, diag)
	})

	t.Run("health component on gameobject does not exist", func(t *testing.T) {
		gsm := gamestatemanager.NewGameStateManager()

		obj := gameobject.NewGameobject(compRegistry)
		gsm.AddGameobject(obj)

		handler := NewDamageEventHandler(gsm)

		evt := &event.DamageEvent{
			ObjectID: obj.GetID(),
			Damage:   10,
		}

		evts, diag := handler.Handle(evt, 1)

		assert.Equal(t, []models.Event{}, evts)
		assert.Equal(t, diagnostic.Level_Warn, diag.Level)
		assert.Equal(t, diagnostic.Audience_User, diag.Audience)
		assert.Equal(t, base.MsgComponentNotFound, diag.Message)
		assert.Equal(t, base.NewErrComponentNotFound(compbase.ComponentName_Health, obj.GetID()), diag.Err)
		assert.Equal(t, obj.GetID(), diag.GameobjectID)
		assert.Equal(t, compbase.ComponentName_Health, diag.ComponentName)
		assert.Equal(t, eventHandler_DamageEventHandler, diag.Source)
	})

	t.Run("damage gameobject but health not exhausted", func(t *testing.T) {
		gsm := gamestatemanager.NewGameStateManager()

		obj := gameobject.NewGameobject(compRegistry)

		initialHealth := 100
		healthComp := component.NewHealth(initialHealth)
		err := obj.AddComponent(healthComp)
		require.NoError(t, err)

		gsm.AddGameobject(obj)

		handler := NewDamageEventHandler(gsm)

		damage := 10
		evt := &event.DamageEvent{
			ObjectID: obj.GetID(),
			Damage:   damage,
		}

		evts, diag := handler.Handle(evt, 1)

		assert.Equal(t, []models.Event{}, evts)
		assert.Nil(t, diag)

		expectedHealth := initialHealth - damage
		assert.Equal(t, expectedHealth, healthComp.GetHealth())
	})

	t.Run("damage gameobject but health exhausted", func(t *testing.T) {
		gsm := gamestatemanager.NewGameStateManager()

		obj := gameobject.NewGameobject(compRegistry)

		initialHealth := 100
		healthComp := component.NewHealth(initialHealth)
		err := obj.AddComponent(healthComp)
		require.NoError(t, err)

		gsm.AddGameobject(obj)

		handler := NewDamageEventHandler(gsm)

		damage := 100
		evt := &event.DamageEvent{
			ObjectID: obj.GetID(),
			Damage:   damage,
		}

		evts, diag := handler.Handle(evt, 1)

		assert.Equal(t, []models.Event{
			&event.DestroyGameobjectEvent{
				ObjID: obj.GetID(),
			},
		}, evts)
		assert.Nil(t, diag)

		expectedHealth := initialHealth - damage
		assert.Equal(t, expectedHealth, healthComp.GetHealth())
	})
}
