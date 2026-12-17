package eventhandler

import (
	"slices"
	"time"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	compbase "github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
)

const (
	eventHandler_OnCollisionDestroyHandler = "OnCollisionDestroyHandler"
	eventHandler_OnCollisionDamageHandler  = "OnCollisionDamageHandler"
)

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
	ok, obj1, err := ocdh.gsm.GetGameobject(collisionOccuredEvt.Obj1_ID)
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(collisionOccuredEvt.Obj1_ID).AtSource(eventHandler_OnCollisionDestroyHandler)
	}
	if !ok {
		return []models.Event{}, nil
	}
	ok, obj2, err := ocdh.gsm.GetGameobject(collisionOccuredEvt.Obj2_ID)
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(collisionOccuredEvt.Obj2_ID).AtSource(eventHandler_OnCollisionDestroyHandler)
	}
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

	handleDestroy := func(attacker, target *gameobject.Gameobject) (models.Event, *diagnostic.Diagnostic) {
		comp, found := attacker.GetComponent(compbase.ComponentName_OnCollisionDestroy)
		if found {
			onCollisionDestroyComp, ok := comp.(*component.OnCollisionDestroy)
			if !ok {
				err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_OnCollisionDestroy, comp.GetComponentName())
				return nil, diagnostic.NewDiagnostic(
					diagnostic.Level_Error,
					base.MsgComponentNotFound,
				).ForAudience(diagnostic.Audience_Developer).WithError(err).
					ForGameobject(attacker.GetID()).ForComponent(compbase.ComponentName_OnCollisionDestroy).
					AtSource(eventHandler_OnCollisionDestroyHandler)
			}
			if slices.Contains(onCollisionDestroyComp.GetGroups(), target.GetGroup()) {
				return &event.DestroyGameobjectEvent{
					ObjID: target.GetID(),
				}, nil
			}
		}
		return nil, nil
	}

	evt, diag := handleDestroy(obj1, obj2)
	if diag != nil {
		return nil, diag
	}
	if evt != nil {
		evts = append(evts, evt)
	}

	evt, diag = handleDestroy(obj2, obj1)
	if diag != nil {
		return nil, diag
	}
	if evt != nil {
		evts = append(evts, evt)
	}

	return evts, nil
}

// Handles the collision occurred event for the OnCollisionDamage component
type OnCollisionDamageHandler struct {
	gsm *gamestatemanager.GameStateManager
}

func NewOnCollisionDamageHandler(gsm *gamestatemanager.GameStateManager) *OnCollisionDamageHandler {
	return &OnCollisionDamageHandler{
		gsm: gsm,
	}
}

// Handles the CollisionOccuredEvent and sends out a request to damage the gameobject
func (ocdh *OnCollisionDamageHandler) Handle(evt models.Event, dt float64) ([]models.Event, *diagnostic.Diagnostic) {
	collisionOccuredEvt, ok := evt.(*event.CollisionOccuredEvent)
	if !ok {
		err := base.NewErrEventTypeMismatch(base.Event_CollisionOccuredEvent, evt.GetEventName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgExpectedEventTypeNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(eventHandler_OnCollisionDamageHandler)
	}

	/*
	 obj not found should not return a diagnostic or error
	 the reason is that the gameobject could have been destroyed before executing the event
	 this would not lead to a situation of error
	 But if even one object is not present the handler should return
	*/
	ok, obj1, err := ocdh.gsm.GetGameobject(collisionOccuredEvt.Obj1_ID)
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(collisionOccuredEvt.Obj1_ID).AtSource(eventHandler_OnCollisionDamageHandler)
	}
	if !ok {
		return []models.Event{}, nil
	}
	ok, obj2, err := ocdh.gsm.GetGameobject(collisionOccuredEvt.Obj2_ID)
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(collisionOccuredEvt.Obj2_ID).AtSource(eventHandler_OnCollisionDamageHandler)
	}
	if !ok {
		return []models.Event{}, nil
	}

	evts := []models.Event{}

	/*
		If the OnCollisionDamage component is not present on the objects. This should:
		- neither produce an diagnostic for debugging
		- nor be returned from here

		The handler should only stop processing if both the objects do not have the component
	*/

	handleDamage := func(attacker, target *gameobject.Gameobject) (models.Event, *diagnostic.Diagnostic) {
		comp, found := attacker.GetComponent(compbase.ComponentName_OnCollisionDamage)
		if found {
			onCollisionDamageComp, ok := comp.(*component.OnCollisionDamage)
			if !ok {
				err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_OnCollisionDamage, comp.GetComponentName())
				return nil, diagnostic.NewDiagnostic(
					diagnostic.Level_Error,
					base.MsgComponentNotFound,
				).ForAudience(diagnostic.Audience_Developer).WithError(err).
					ForGameobject(attacker.GetID()).ForComponent(compbase.ComponentName_OnCollisionDamage).
					AtSource(eventHandler_OnCollisionDamageHandler)
			}
			damageCfg, ok := onCollisionDamageComp.GetDamageConfig(target.GetGroup())
			attackTime := time.Now()
			if ok && attackTime.Sub(damageCfg.LastAttackTime) > time.Millisecond*time.Duration(damageCfg.CoolDownMs) {
				if err := onCollisionDamageComp.SetLastAttackTime(target.GetGroup(), attackTime); err != nil {
					return nil, diagnostic.NewDiagnostic(
						diagnostic.Level_Error,
						"failed to update last attack time",
					).ForAudience(diagnostic.Audience_Developer).WithError(err).
						ForGameobject(attacker.GetID()).ForComponent(compbase.ComponentName_OnCollisionDamage).
						AtSource(eventHandler_OnCollisionDamageHandler)
				}
				return &event.DamageEvent{
					ObjectID: target.GetID(),
					Damage:   damageCfg.Damage,
				}, nil
			}
		}
		return nil, nil
	}

	evt, diag := handleDamage(obj1, obj2)
	if diag != nil {
		return evts, diag
	}
	if evt != nil {
		evts = append(evts, evt)
	}

	evt, diag = handleDamage(obj2, obj1)
	if diag != nil {
		return evts, diag
	}
	if evt != nil {
		evts = append(evts, evt)
	}
	return evts, nil
}

var _ models.EventHandler = &OnCollisionDamageHandler{}
var _ models.EventHandler = &OnCollisionDestroyHandler{}
