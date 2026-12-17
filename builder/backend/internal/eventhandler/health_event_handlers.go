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

const eventHandler_DamageEventHandler = "DamageEventHandler"

// handles the damageEvent and reduces health of the object based on event context
type DamageEventHandler struct {
	gsm *gamestatemanager.GameStateManager
}

func NewDamageEventHandler(gsm *gamestatemanager.GameStateManager) *DamageEventHandler {
	return &DamageEventHandler{
		gsm: gsm,
	}
}

// handles the damageEvent and sends out a destroyGameobject request if the objects health exhausts
func (deh *DamageEventHandler) Handle(evt models.Event, dt float64) ([]models.Event, *diagnostic.Diagnostic) {
	damageEvt, ok := evt.(*event.DamageEvent)
	if !ok {
		err := base.NewErrEventTypeMismatch(base.Event_DamageEvent, evt.GetEventName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgExpectedEventTypeNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(eventHandler_DamageEventHandler)
	}

	ok, obj, err := deh.gsm.GetGameobject(damageEvt.ObjectID)
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(damageEvt.ObjectID).AtSource(eventHandler_DamageEventHandler)
	}
	if !ok {
		// no need to return a diagnostic for this as the gameobject could be destroyed because of health exhaustion
		// hence this condition is not treated as an error
		return []models.Event{}, nil
	}

	comp, found := obj.GetComponent(compbase.ComponentName_Health)
	if !found {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Health, obj.GetID())
		return []models.Event{}, diagnostic.NewDiagnostic(
			diagnostic.Level_Warn,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_User).WithError(err).
			ForGameobject(obj.GetID()).ForComponent(compbase.ComponentName_Health).
			AtSource(eventHandler_DamageEventHandler)
	}
	healthComp, ok := comp.(*component.Health)
	if !ok {
		err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_Health, comp.GetComponentName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(obj.GetID()).ForComponent(compbase.ComponentName_Health).
			AtSource(eventHandler_DamageEventHandler)
	}

	healthComp.Subtract(damageEvt.Damage)

	if healthComp.HasNoHealth() {
		return []models.Event{
			&event.DestroyGameobjectEvent{
				ObjID: damageEvt.ObjectID,
			},
		}, nil
	}

	return []models.Event{}, nil
}

var _ models.EventHandler = &DamageEventHandler{}
