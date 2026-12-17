package collisionsystem

import (
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	compbase "github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
)

const eventHandler_CollisionHandler = "CollisionHandler"
const collisionDetectionHandler = "DetectCollisionHandler"

// Stores the overlap detected between the 2 objects
// all 4 positive 					-> collision occurred
// atleast 1 zero rest positive		-> edge touching
// atleast 1 negative 				-> no collision
type collisionOverlap struct {
	Left   float64 // left overlap
	Right  float64 // right overlap
	Top    float64 // top overlap
	Bottom float64 // bottom overlap
}

// calculates and returns the collision overlap for the 2 transforms using AABB theorem of geometry
// Here the calculation is done considering the PrimaryObj as the source object for whom overlap is calculated
func calculateOverlap(primaryObj_transform, secondaryObj_transform *component.Transform) collisionOverlap {
	x1, y1 := primaryObj_transform.GetPosition()
	w1, h1 := primaryObj_transform.GetDimension()

	x2, y2 := secondaryObj_transform.GetPosition()
	w2, h2 := secondaryObj_transform.GetDimension()

	return collisionOverlap{
		Left:   x1 + w1 - x2,
		Right:  x2 + w2 - x1,
		Top:    y1 + h1 - y2,
		Bottom: y2 + h2 - y1,
	}
}

// Detects and Resolves collisions between gameobjects
type CollisionSystem struct {
	gsm *gamestatemanager.GameStateManager
}

func NewCollisionSystem(gsm *gamestatemanager.GameStateManager) *CollisionSystem {
	return &CollisionSystem{
		gsm: gsm,
	}
}

// Detects collision between pairs via the AABB theorem of geometry
func (cs *CollisionSystem) DetectCollision(obj1, obj2 *gameobject.Gameobject) (bool, *diagnostic.Diagnostic) {
	// return if any object longer exists
	if obj1 == nil || obj2 == nil {
		return false, nil
	}

	// check both have collider and transform component to proceed with detection
	comp, ok := obj1.GetComponent(compbase.ComponentName_Collider)
	if !ok {
		return false, nil
	}
	_, ok = comp.(*component.Collider)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Collider, obj1.GetID())
		return false, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(obj1.GetID()).ForComponent(compbase.ComponentName_Collider).
			AtSource(collisionDetectionHandler)
	}
	comp, ok = obj1.GetComponent(compbase.ComponentName_Transform)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Transform, obj1.GetID())
		return false, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_User).WithError(err).
			ForGameobject(obj1.GetID()).ForComponent(compbase.ComponentName_Transform).
			AtSource(collisionDetectionHandler)
	}
	obj1_transformComp, ok := comp.(*component.Transform)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Transform, obj1.GetID())
		return false, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(obj1.GetID()).ForComponent(compbase.ComponentName_Transform).
			AtSource(collisionDetectionHandler)
	}

	comp, ok = obj2.GetComponent(compbase.ComponentName_Collider)
	if !ok {
		return false, nil
	}
	_, ok = comp.(*component.Collider)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Collider, obj2.GetID())
		return false, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(obj2.GetID()).ForComponent(compbase.ComponentName_Collider).
			AtSource(collisionDetectionHandler)
	}
	comp, ok = obj2.GetComponent(compbase.ComponentName_Transform)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Transform, obj2.GetID())
		return false, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_User).WithError(err).
			ForGameobject(obj2.GetID()).ForComponent(compbase.ComponentName_Transform).
			AtSource(collisionDetectionHandler)
	}
	obj2_transformComp, ok := comp.(*component.Transform)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Transform, obj2.GetID())
		return false, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(obj2.GetID()).ForComponent(compbase.ComponentName_Transform).
			AtSource(collisionDetectionHandler)
	}

	// detect if the collision occurred between them or not
	overlap := calculateOverlap(obj1_transformComp, obj2_transformComp)

	xOverlap := min(overlap.Left, overlap.Right)
	yOverlap := min(overlap.Top, overlap.Bottom)

	return xOverlap > 0 && yOverlap > 0, nil
}

// Handle the CollisionOccuredEvent and resolves the collision between them
func (cs *CollisionSystem) Handle(evt models.Event, _ float64) ([]models.Event, *diagnostic.Diagnostic) {
	collidedEvt, ok := evt.(*event.CollisionOccuredEvent)
	if !ok {
		err := base.NewErrEventTypeMismatch(base.Event_CollisionOccuredEvent, evt.GetEventName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgExpectedEventTypeNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(eventHandler_CollisionHandler)
	}

	// fetch gameobjects
	ok, primary, err := cs.gsm.GetGameobject(collidedEvt.Obj1_ID)
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(collidedEvt.Obj1_ID).AtSource(eventHandler_CollisionHandler)
	}
	if !ok {
		err := base.NewErrGameobjectNotFound(collidedEvt.Obj1_ID)
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgGameobjectNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(collidedEvt.Obj1_ID).AtSource(eventHandler_CollisionHandler)
	}
	ok, secondary, err := cs.gsm.GetGameobject(collidedEvt.Obj2_ID)
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(collidedEvt.Obj2_ID).AtSource(eventHandler_CollisionHandler)
	}
	if !ok {
		err := base.NewErrGameobjectNotFound(collidedEvt.Obj2_ID)
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgGameobjectNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(collidedEvt.Obj2_ID).AtSource(eventHandler_CollisionHandler)
	}

	// fetch Collider and Transform components
	comp, ok := primary.GetComponent(compbase.ComponentName_Collider)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Collider, primary.GetID())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(primary.GetID()).ForComponent(compbase.ComponentName_Collider).
			AtSource(eventHandler_CollisionHandler)
	}
	primary_colliderComp, ok := comp.(*component.Collider)
	if !ok {
		err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_Collider, comp.GetComponentName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(primary.GetID()).ForComponent(compbase.ComponentName_Collider).
			AtSource(eventHandler_CollisionHandler)
	}
	comp, ok = primary.GetComponent(compbase.ComponentName_Transform)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Transform, primary.GetID())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(primary.GetID()).ForComponent(compbase.ComponentName_Transform).
			AtSource(eventHandler_CollisionHandler)
	}
	primary_transformComp, ok := comp.(*component.Transform)
	if !ok {
		err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_Transform, comp.GetComponentName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(primary.GetID()).ForComponent(compbase.ComponentName_Transform).
			AtSource(eventHandler_CollisionHandler)
	}

	comp, ok = secondary.GetComponent(compbase.ComponentName_Collider)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Collider, secondary.GetID())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(secondary.GetID()).ForComponent(compbase.ComponentName_Collider).
			AtSource(eventHandler_CollisionHandler)
	}
	secondary_colliderComp, ok := comp.(*component.Collider)
	if !ok {
		err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_Collider, comp.GetComponentName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(secondary.GetID()).ForComponent(compbase.ComponentName_Collider).
			AtSource(eventHandler_CollisionHandler)
	}
	comp, ok = secondary.GetComponent(compbase.ComponentName_Transform)
	if !ok {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Transform, secondary.GetID())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(secondary.GetID()).ForComponent(compbase.ComponentName_Transform).
			AtSource(eventHandler_CollisionHandler)
	}
	secondary_transformComp, ok := comp.(*component.Transform)
	if !ok {
		err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_Transform, comp.GetComponentName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			base.MsgComponentNotFound,
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(secondary.GetID()).ForComponent(compbase.ComponentName_Transform).
			AtSource(eventHandler_CollisionHandler)
	}

	// check if either is movable, then only it makes sense for resolution
	primary_movable := !primary_colliderComp.IsImmovable()
	secondary_movable := !secondary_colliderComp.IsImmovable()

	if !primary_movable && !secondary_movable {
		return []models.Event{}, nil
	}

	// calculate collision
	overlap := calculateOverlap(primary_transformComp, secondary_transformComp)

	xResolution := min(overlap.Left, overlap.Right)
	yResolution := min(overlap.Top, overlap.Bottom)

	if xResolution <= 0 || yResolution <= 0 {
		return []models.Event{}, nil
	}

	// resolve collision
	xPrimary, yPrimary := primary_transformComp.GetPosition()
	xSecondary, ySecondary := secondary_transformComp.GetPosition()

	var dx, dy float64
	if xResolution < yResolution {
		if xResolution == overlap.Left {
			dx = -overlap.Left
		} else {
			dx = overlap.Right
		}
	} else {
		if yResolution == overlap.Top {
			dy = -overlap.Top
		} else {
			dy = overlap.Bottom
		}
	}

	/*
		Note:
			the resolution is not smoothened by delta time (dt) every frame because:
			- The calculations of resolution are exact and represents the value that is dependent on the frame heavily
				and as it is frame dependent there is no need for dt smoothening here
	*/

	switch {
	case primary_movable && secondary_movable:
		primary_transformComp.UpdatePosition(xPrimary+dx/2, yPrimary+dy/2)
		secondary_transformComp.UpdatePosition(xSecondary-dx/2, ySecondary-dy/2)
	case primary_movable:
		primary_transformComp.UpdatePosition(xPrimary+dx, yPrimary+dy)
	case secondary_movable:
		secondary_transformComp.UpdatePosition(xSecondary-dx, ySecondary-dy)
	}

	return []models.Event{}, nil
}

var _ models.EventHandler = &CollisionSystem{}

var system *CollisionSystem = NewCollisionSystem(gamestatemanager.Get())

func Get() *CollisionSystem {
	return system
}
