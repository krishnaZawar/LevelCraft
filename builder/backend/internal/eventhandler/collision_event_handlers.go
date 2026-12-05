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
				ObjID: obj2.GetID(),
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
				ObjID: obj1.GetID(),
			})
		}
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
		If the OnCollisionDamage component is not present on the objects. This should:
		- neither produce an diagnostic for debugging
		- nor be returned from here

		The handler should only stop processing if both the objects do not have the component
	*/
	comp, found := obj1.GetComponent(compbase.ComponentName_OnCollisionDamage)
	if found {
		obj1_onCollisionDamageComp, ok := comp.(*component.OnCollisionDamage)
		if !ok {
			err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_OnCollisionDamage, comp.GetComponentName())
			return nil, diagnostic.NewDiagnostic(
				diagnostic.Level_Error,
				base.MsgComponentNotFound,
			).ForAudience(diagnostic.Audience_Developer).WithError(err).
				ForGameobject(obj1.GetID()).ForComponent(compbase.ComponentName_OnCollisionDamage).
				AtSource(eventHandler_OnCollisionDamageHandler)
		}
		damageCfg, ok := obj1_onCollisionDamageComp.GetDamageConfig(obj2.GetGroup())
		attackTime := time.Now()
		if ok && attackTime.Sub(damageCfg.LastAttackTime) > time.Millisecond*time.Duration(damageCfg.CoolDownMs) {
			if err := obj1_onCollisionDamageComp.SetLastAttackTime(obj2.GetGroup(), attackTime); err != nil {
				return evts, diagnostic.NewDiagnostic(
					diagnostic.Level_Error,
					"failed to update last attack time",
				).ForAudience(diagnostic.Audience_Developer).WithError(err).
					ForGameobject(obj1.GetID()).ForComponent(compbase.ComponentName_OnCollisionDamage).
					AtSource(eventHandler_OnCollisionDamageHandler)
			}
			evts = append(evts, &event.DamageEvent{
				ObjectID: obj2.GetID(),
				Damage:   damageCfg.Damage,
			})
		}
	}

	comp, found = obj2.GetComponent(compbase.ComponentName_OnCollisionDamage)
	if found {
		obj2_onCollisionDamageComp, ok := comp.(*component.OnCollisionDamage)
		if !ok {
			err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_OnCollisionDamage, comp.GetComponentName())
			return nil, diagnostic.NewDiagnostic(
				diagnostic.Level_Error,
				base.MsgComponentNotFound,
			).ForAudience(diagnostic.Audience_Developer).WithError(err).
				ForGameobject(obj2.GetID()).ForComponent(compbase.ComponentName_OnCollisionDamage).
				AtSource(eventHandler_OnCollisionDamageHandler)
		}
		damageCfg, ok := obj2_onCollisionDamageComp.GetDamageConfig(obj1.GetGroup())
		attackTime := time.Now()
		if ok && attackTime.Sub(damageCfg.LastAttackTime) > time.Millisecond*time.Duration(damageCfg.CoolDownMs) {
			if err := obj2_onCollisionDamageComp.SetLastAttackTime(obj1.GetGroup(), attackTime); err != nil {
				return evts, diagnostic.NewDiagnostic(
					diagnostic.Level_Error,
					"failed to update last attack time",
				).ForAudience(diagnostic.Audience_Developer).WithError(err).
					ForGameobject(obj2.GetID()).ForComponent(compbase.ComponentName_OnCollisionDamage).
					AtSource(eventHandler_OnCollisionDamageHandler)
			}
			evts = append(evts, &event.DamageEvent{
				ObjectID: obj1.GetID(),
				Damage:   damageCfg.Damage,
			})
		}
	}

	return evts, nil
}

var _ models.EventHandler = &OnCollisionDamageHandler{}
var _ models.EventHandler = &OnCollisionDestroyHandler{}
