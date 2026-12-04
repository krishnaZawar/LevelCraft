package event

import (
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
)

// Indicates that a gameobject should be deleted from the game
type DestroyGameobjectEvent struct {
	ObjID string // id of the gameobject that should be destroyed
}

func (dge *DestroyGameobjectEvent) GetEventName() string {
	return base.Event_DestroyGameobjectEvent
}

var _ models.Event = &DestroyGameobjectEvent{}
