package eventhandler

import (
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	compbase "github.com/krishnaZawar/LevelCraft/utils/component/base"
)

const eventHandler_moveEventHandler = "MoveEventHandler"

// handles the move event and updates the game state accordingly
// This is handled by the Transform Component as that is responsible for the object positioning
type MoveEventHandler struct {
	gsm *gamestatemanager.GameStateManager
}

func NewMoveEventHandler(gsm *gamestatemanager.GameStateManager) *MoveEventHandler {
	return &MoveEventHandler{
		gsm: gsm,
	}
}

// Handles the MoveEvent and Updates the transform component for that object
func (meh *MoveEventHandler) Handle(evt models.Event, dt float64) ([]models.Event, *diagnostic.Diagnostic) {
	moveEvt, ok := evt.(*event.MoveEvent)
	if !ok {
		err := base.NewErrEventTypeMismatch(base.Event_MoveEvent, evt.GetEventName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgExpectedEventTypeNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(eventHandler_moveEventHandler)
	}

	ok, obj, err := meh.gsm.GetGameobject(moveEvt.GameobjectID)
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(moveEvt.GameobjectID).AtSource(eventHandler_moveEventHandler)
	}
	if !ok {
		err := base.NewErrGameobjectNotFound(moveEvt.GameobjectID)
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgGameobjectNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(moveEvt.GameobjectID).AtSource(eventHandler_moveEventHandler)
	}

	comp, ok := obj.GetComponent(compbase.ComponentName_Transform)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Transform, moveEvt.GameobjectID)
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_User).WithError(err).
			ForGameobject(moveEvt.GameobjectID).ForComponent(compbase.ComponentName_Transform).
			AtSource(eventHandler_moveEventHandler)
	}

	transformComp, ok := comp.(*component.Transform)
	if !ok {
		err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_Transform, comp.GetComponentName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(moveEvt.GameobjectID).ForComponent(compbase.ComponentName_Transform).
			AtSource(eventHandler_moveEventHandler)
	}

	x, y := transformComp.GetPosition()

	newX := x + moveEvt.MoveX*dt
	newY := y + moveEvt.MoveY*dt

	transformComp.UpdatePosition(newX, newY)

	return []models.Event{}, nil
}

var _ models.EventHandler = &MoveEventHandler{}
