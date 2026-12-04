package eventhandler

import (
	"slices"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	compbase "github.com/krishnaZawar/LevelCraft/utils/component/base"
)

const eventHandler_OnCollisionDestroyHandler = "OnCollisionDestroyHandler"

// Handles the collision occurred event for the OnCollisionDestroy component
type OnCollisionDestroyHandler struct {
	gsm *gamestatemanager.GameStateManager
}

func NewOnCollisionDestroyHandler(gsm *gamestatemanager.GameStateManager) *OnCollisionDestroyHandler {
	return &OnCollisionDestroyHandler{
		gsm: gsm,
	}
}

// Handles the CollisionOccuredEvent and sends out a request to destroy the gameobject
func (ocdh *OnCollisionDestroyHandler) Handle(evt models.Event, dt float64) ([]models.Event, *diagnostic.Diagnostic) {
	collisionOccuredEvt, ok := evt.(*event.CollisionOccuredEvent)
	if !ok {
		err := base.NewErrEventTypeMismatch(base.Event_CollisionOccuredEvent, evt.GetEventName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgExpectedEventTypeNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(eventHandler_OnCollisionDestroyHandler)
	}

	/*
	 obj not found should not return a diagnostic or error
	 the reason is that the gameobject could have been destroyed before executing the event
	 this would not lead to a situation of error
	 But if even one object is not present the handler should return
	*/
	obj1, ok := ocdh.gsm.GetGameobject(collisionOccuredEvt.Obj1_ID)
	if !ok {
		return []models.Event{}, nil
	}
	obj2, ok := ocdh.gsm.GetGameobject(collisionOccuredEvt.Obj2_ID)
	if !ok {
		return []models.Event{}, nil
	}

	evts := []models.Event{}

	/*
		If the OnCollisionDestroy component is not present on the objects. This should:
		- neither produce an diagnostic for debugging
		- nor be returned from here

		The handler should only stop processing if both the objects do not have the component
	*/
	comp, found := obj1.GetComponent(compbase.ComponentName_OnCollisionDestroy)
	if found {
		obj1_onCollisionDestroyComp, ok := comp.(*component.OnCollisionDestroy)
		if !ok {
			err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_OnCollisionDestroy, comp.GetComponentName())
			return nil, diagnostic.NewDiagnostic(
				diagnostic.Level_Error,
				base.MsgComponentNotFound,
			).ForAudience(diagnostic.Audience_Developer).WithError(err).
				ForGameobject(obj1.GetID()).ForComponent(compbase.ComponentName_OnCollisionDestroy).
				AtSource(eventHandler_OnCollisionDestroyHandler)
		}
		if slices.Contains(obj1_onCollisionDestroyComp.GetGroups(), obj2.GetGroup()) {
			evts = append(evts, &event.DestroyGameobjectEvent{
				ObjID: obj1.GetID(),
			})
		}
	}

	comp, found = obj2.GetComponent(compbase.ComponentName_OnCollisionDestroy)
	if found {
		obj2_onCollisionDestroyComp, ok := comp.(*component.OnCollisionDestroy)
		if !ok {
			err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_OnCollisionDestroy, comp.GetComponentName())
			return nil, diagnostic.NewDiagnostic(
				diagnostic.Level_Error,
				base.MsgComponentNotFound,
			).ForAudience(diagnostic.Audience_Developer).WithError(err).
				ForGameobject(obj2.GetID()).ForComponent(compbase.ComponentName_OnCollisionDestroy).
				AtSource(eventHandler_OnCollisionDestroyHandler)
		}
		if slices.Contains(obj2_onCollisionDestroyComp.GetGroups(), obj1.GetGroup()) {
			evts = append(evts, &event.DestroyGameobjectEvent{
				ObjID: obj2.GetID(),
			})
		}
	}

	return evts, nil
}

var _ models.EventHandler = &OnCollisionDestroyHandler{}
