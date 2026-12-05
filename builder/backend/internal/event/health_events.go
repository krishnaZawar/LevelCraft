package event

import (
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
)

// damage event emits a request to reduce the health of gameobject
type DamageEvent struct {
	ObjectID string // objectID of the object whose health is to be reduced
	Damage   int    // amount of damage the object will take
}

func (de *DamageEvent) GetEventName() string {
	return base.Event_DamageEvent
}

var _ models.Event = &DamageEvent{}
