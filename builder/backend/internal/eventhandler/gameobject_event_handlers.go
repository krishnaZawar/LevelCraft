package eventhandler

import (
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
)

const eventHandler_DestroyGameobjecEventHandler = "DestroyGameobjectEventHandler"

// Handles the destroy gameobject event and removes the gamobject from the scene
type DestroyGameobjectEventHandler struct {
	gsm *gamestatemanager.GameStateManager
}

func NewDestroyGameobjectEventHandler(gsm *gamestatemanager.GameStateManager) *DestroyGameobjectEventHandler {
	return &DestroyGameobjectEventHandler{
		gsm: gsm,
	}
}

func (dgeh *DestroyGameobjectEventHandler) Handle(evt models.Event, dt float64) ([]models.Event, *diagnostic.Diagnostic) {
	destroyGameobjectEvt, ok := evt.(*event.DestroyGameobjectEvent)
	if !ok {
		err := base.NewErrEventTypeMismatch(base.Event_DestroyGameobjectEvent, evt.GetEventName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgExpectedEventTypeNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(eventHandler_DestroyGameobjecEventHandler)
	}

	_, ok = dgeh.gsm.GetGameobject(destroyGameobjectEvt.ObjID)
	if !ok {
		return []models.Event{}, nil
	}
	dgeh.gsm.DeleteGameobject(destroyGameobjectEvt.ObjID)

	return []models.Event{}, diagnostic.NewDiagnostic(
		diagnostic.Level_Info,
		"gameobject destroyed",
	).ForAudience(diagnostic.Audience_User).ForGameobject(destroyGameobjectEvt.ObjID)
}

var _ models.EventHandler = &DestroyGameobjectEventHandler{}
