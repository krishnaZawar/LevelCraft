package eventgenerator

import (
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	compbase "github.com/krishnaZawar/LevelCraft/utils/component/base"
)

const eventGenerator_InputMovementEventGenerator = "InputMovementEventGenerator"

// Generates the Events that the InputMovement component should emit
// if any key that interacts with it is pressed
type InputMovementEventGenerator struct {
	gsm *gamestatemanager.GameStateManager
}

func NewInputMovementEventGenerator(gsm *gamestatemanager.GameStateManager) *InputMovementEventGenerator {
	return &InputMovementEventGenerator{
		gsm: gsm,
	}
}

// Generates the MoveEvent event for the object to update its Transform and draw the new gamestatee
func (imeg *InputMovementEventGenerator) GenerateEvents(ctx EventGeneratorCtx) ([]models.Event, *diagnostic.Diagnostic) {
	if ctx.Component == nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"nil component passed",
		).ForAudience(diagnostic.Audience_Developer).
			WithError(base.ErrNilComponentPassed).
			AtSource(eventGenerator_InputMovementEventGenerator)
	}
	inputComp, ok := ctx.Component.(*component.InputMovement)
	if !ok {
		err := base.NewErrComponentTypeMisMatch(compbase.ComponentName_InputMovement, ctx.Component.GetComponentName())
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"component type mismatch",
		).ForAudience(diagnostic.Audience_Developer).
			WithError(err).ForGameobject(ctx.GameobjectID).
			AtSource(eventGenerator_InputMovementEventGenerator)
	}

	ok, _, err := imeg.gsm.GetGameobject(ctx.GameobjectID)
	if err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"error fetching gameobject",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).
			ForGameobject(ctx.GameobjectID).AtSource(eventGenerator_InputMovementEventGenerator)

	}
	if !ok {
		err := base.NewErrGameobjectNotFound(ctx.GameobjectID)
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"gameobject not found",
		).ForAudience(diagnostic.Audience_Developer).
			WithError(err).ForGameobject(ctx.GameobjectID).
			AtSource(eventGenerator_InputMovementEventGenerator)
	}

	xdir, ydir := inputComp.GetDirections(ctx.InputKey)

	return []models.Event{
		&event.MoveEvent{
			GameobjectID: ctx.GameobjectID,
			MoveX:        float64(xdir) * inputComp.GetSpeed(),
			MoveY:        float64(ydir) * inputComp.GetSpeed(),
		},
	}, nil
}

var _ EventGenerator = &InputMovementEventGenerator{}
