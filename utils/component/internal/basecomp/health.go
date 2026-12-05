package basecomp

import (
	"encoding/json"
	"fmt"

	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/models"
)

const (
	// default vitality of the gameobject
	defaultHealth = 100
)

var ErrHealthNotPositive = fmt.Errorf("ComponentError: health of an object cannot be set as negative or zero on initialization")

// Health is used to define the health/vitality of the component
// All the damage/healing will affect this component
// Initial config should always hold positive health value
type Health struct {
	health int // vitality the gameobject holds right now
}

// intermediary structure of Color used for marshalling and unmarshalling component details
type healthJSON struct {
	Health int `json:"health"`
}

// internal function used to register the base component copy with the componentRegistry
func NewBaseHealth() *Health {
	return &Health{
		health: defaultHealth,
	}
}

// negative or zero health passed is rejected
func NewHealth(health int) *Health {
	h := NewBaseHealth()

	if health > 0 {
		// makes health 0 and then adds it
		h.Subtract(defaultHealth)
		h.Add(health)
	}
	return h
}

// adds health to the gameobject
// addition accepts only positive health
// if negative health is passed, addition is rejected
func (h *Health) Add(health int) {
	h.health += max(health, 0)
}

// subtracts health from the gameobject
// subtraction accepts only positive health
// if negative health is passed, subtraction is rejected
func (h *Health) Subtract(health int) {
	h.health -= max(health, 0)
}

// returns the current health of the object
func (h *Health) GetHealth() int {
	return h.health
}

// checks if the health of the gameobject has exhausted or not
func (h *Health) HasNoHealth() bool {
	return h.health <= 0
}

// Returns the name of the component
func (h *Health) GetComponentName() string {
	return base.ComponentName_Health
}

// Returns a snapshot of the complete data stored in the component
func (h *Health) GetComponentDetails() models.ComponentDetails {
	data := healthJSON{
		Health: h.health,
	}
	byteData, _ := json.Marshal(data)
	return models.ComponentDetails{
		Name: h.GetComponentName(),
		Data: json.RawMessage(byteData),
	}
}

// Build component from provided details
func (h *Health) BuildFromDetails(data json.RawMessage) error {
	var componentData healthJSON
	err := json.Unmarshal(data, &componentData)
	if err != nil {
		return err
	}

	if componentData.Health <= 0 {
		return ErrHealthNotPositive
	}

	h.health = componentData.Health

	return nil
}

// no interaction possible
func (h *Health) HandlesInput(input string) bool {
	return false
}

var _ models.Component = &Health{}
