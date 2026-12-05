package eventmanager

import (
	"testing"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/eventhandler"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/stretchr/testify/assert"
)

type MockEventHandler struct {
	mockHandle func(models.Event, float64) ([]models.Event, *diagnostic.Diagnostic)
}

func (meh *MockEventHandler) Handle(evt models.Event, dt float64) ([]models.Event, *diagnostic.Diagnostic) {
	return meh.mockHandle(evt, dt)
}

func Test_registerHandlers(t *testing.T) {
	gsm := &gamestatemanager.GameStateManager{}
	evtManager := NewEventManager()
	registerHandlers(evtManager, gsm)

	assert.Equal(t, 4, evtManager.Size())

	tests := []struct {
		name             string
		eventName        string
		expectedHandlers []models.EventHandler
	}{
		{
			name:      "MoveEvent Handlers",
			eventName: base.Event_MoveEvent,
			expectedHandlers: []models.EventHandler{
				eventhandler.NewMoveEventHandler(gsm),
			},
		},
		{
			name:      "CollisionOccuredEvent Handlers",
			eventName: base.Event_CollisionOccuredEvent,
			expectedHandlers: []models.EventHandler{
				eventhandler.NewOnCollisionDestroyHandler(gsm),
				eventhandler.NewOnCollisionDamageHandler(gsm),
			},
		},
		{
			name:      "DestroyGameobjectEvent Handlers",
			eventName: base.Event_DestroyGameobjectEvent,
			expectedHandlers: []models.EventHandler{
				eventhandler.NewDestroyGameobjectEventHandler(gsm),
			},
		},
		{
			name:      "DamageEvent Handlers",
			eventName: base.Event_DamageEvent,
			expectedHandlers: []models.EventHandler{
				eventhandler.NewDamageEventHandler(gsm),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handlers, ok := evtManager.GetHandler(tt.eventName)
			assert.Equal(t, true, ok)
			for _, expected := range tt.expectedHandlers {
				assert.Contains(t, handlers, expected)
			}
		})
	}
}

func Test_EventManager(t *testing.T) {
	evtManager := NewEventManager()

	name := "temp"
	handler := &MockEventHandler{
		mockHandle: func(e models.Event, dt float64) ([]models.Event, *diagnostic.Diagnostic) {
			return []models.Event{}, &diagnostic.Diagnostic{
				Level:   diagnostic.Level_Info,
				Message: "dummy resp",
			}
		},
	}

	evtManager.Register(name, handler)
	val, ok := evtManager.GetHandler(name)
	assert.Equal(t, val, []models.EventHandler{handler})
	assert.Equal(t, true, ok)
}

func Test_NewSingleton(t *testing.T) {
	evtManager := newSingleton()

	assert.NotNil(t, evtManager)
}
