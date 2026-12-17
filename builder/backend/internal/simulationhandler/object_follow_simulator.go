package simulationhandler

import (
	"math"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	compbase "github.com/krishnaZawar/LevelCraft/utils/component/base"
)

const simulationHandler_ObjectFollowSimulator = "ObjectFollowSimulator"

// Runs the simulations the ObjectFollow component is intended to do
type ObjectFollowSimulator struct {
	gsm *gamestatemanager.GameStateManager
}

func NewObjectFollowSimulator(gsm *gamestatemanager.GameStateManager) *ObjectFollowSimulator {
	return &ObjectFollowSimulator{
		gsm: gsm,
	}
}

func (ofs *ObjectFollowSimulator) Simulate(ctx SimulatorCtx) ([]models.Event, *diagnostic.Diagnostic) {
	if ctx.Component == nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"nil component passed",
		).ForAudience(diagnostic.Audience_Developer).
			WithError(base.ErrNilComponentPassed).
			AtSource(simulationHandler_ObjectFollowSimulator)
	}
	objectFollowComp, ok := ctx.Component.(*component.ObjectFollow)
	if !ok {
		err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_ObjectFollow, ctx.Component.GetComponentName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"component type mismatch",
		).ForAudience(diagnostic.Audience_Developer).
			WithError(err).ForGameobject(ctx.GameobjectID).
			AtSource(simulationHandler_ObjectFollowSimulator)
	}

	ok, followerObj, err := ofs.gsm.GetGameobject(ctx.GameobjectID)
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(ctx.GameobjectID).
			AtSource(simulationHandler_ObjectFollowSimulator)
	}
	if !ok {
		err := base.NewErrGameobjectNotFound(ctx.GameobjectID)
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"gameobject not found",
		).ForAudience(diagnostic.Audience_Developer).
			WithError(err).ForGameobject(ctx.GameobjectID).
			AtSource(simulationHandler_ObjectFollowSimulator)
	}

	// verify target exists
	ok, targetObj, err := ofs.gsm.GetGameobject(objectFollowComp.GetObjectID())
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(objectFollowComp.GetObjectID()).
			AtSource(simulationHandler_ObjectFollowSimulator)
	}
	if !ok {
		// return error as nil, because if the targetObj is not found, that is not an error
		// Consider 2 cases:
		// - object died: that is a valid case in game modelling to stop follower simulation
		// - misconfigured object: that is a misconfiguration error that cannot be said as an error
		// Currently will keep it this way, and can update to throw error based on requirements and design
		return []models.Event{}, nil
	}

	// fetch transforms for calculations
	comp, found := followerObj.GetComponent(compbase.ComponentName_Transform)
	if !found {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Transform, followerObj.GetID())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"component not found",
		).ForAudience(diagnostic.Audience_User).
			WithError(err).ForGameobject(followerObj.GetID()).ForComponent(compbase.ComponentName_Transform).
			AtSource(simulationHandler_ObjectFollowSimulator)
	}
	followerTransform, ok := comp.(*component.Transform)
	if !ok {
		err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_Transform, comp.GetComponentName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"component type mismatch",
		).ForAudience(diagnostic.Audience_Developer).
			WithError(err).ForGameobject(followerObj.GetID()).
			AtSource(simulationHandler_ObjectFollowSimulator)
	}

	comp, found = targetObj.GetComponent(compbase.ComponentName_Transform)
	if !found {
		err := base.NewErrComponentNotFound(compbase.ComponentName_Transform, targetObj.GetID())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"component not found",
		).ForAudience(diagnostic.Audience_User).
			WithError(err).ForGameobject(targetObj.GetID()).ForComponent(compbase.ComponentName_Transform).
			AtSource(simulationHandler_ObjectFollowSimulator)
	}
	targetTransform, ok := comp.(*component.Transform)
	if !ok {
		err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_Transform, comp.GetComponentName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"component type mismatch",
		).ForAudience(diagnostic.Audience_Developer).
			WithError(err).ForGameobject(targetObj.GetID()).
			AtSource(simulationHandler_ObjectFollowSimulator)
	}

	followerX, followerY := followerTransform.GetPosition()
	followerW, followerH := followerTransform.GetDimension()
	followerCenterX, followerCenterY := followerX+followerW/2, followerY+followerH/2

	targetX, targetY := targetTransform.GetPosition()
	targetW, targetH := targetTransform.GetDimension()
	targetCenterX, targetCenterY := targetX+targetW/2, targetY+targetH/2

	// calculate direction vector
	dx := targetCenterX - followerCenterX
	dy := targetCenterY - followerCenterY

	stopDist := objectFollowComp.GetStopDistance()

	distance := math.Sqrt(dx*dx + dy*dy)
	if distance <= stopDist {
		return []models.Event{}, nil
	}

	speed := objectFollowComp.GetSpeed()
	moveX := 0.0
	moveY := 0.0
	if dx > 0 {
		moveX = 1
	} else if dx < 0 {
		moveX = -1
	}
	if dy > 0 {
		moveY = 1
	} else if dy < 0 {
		moveY = -1
	}

	return []models.Event{
		&event.MoveEvent{
			GameobjectID: ctx.GameobjectID,
			MoveX:        moveX * speed,
			MoveY:        moveY * speed,
		},
	}, nil
}

var _ SimulationHandler = &ObjectFollowSimulator{}
