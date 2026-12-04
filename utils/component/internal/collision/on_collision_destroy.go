package collision

import (
	"encoding/json"
	"fmt"

	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/models"
)

var ErrGroupsListNotFound = fmt.Errorf("ComponentError: groups list not found")

// Destroys the gameobject if it collides with any of the group present in the "groups" attribute
type OnCollisionDestroy struct {
	groups []string // list of groups that can destroy the gameobject on collision
}

// intermediary structure of OnCollisionDestroy used for marshalling and unmarshalling component details
type onCollisionDestroyJSON struct {
	Groups []string `json:"groups"`
}

// internal function used to register the base component copy with the componentRegistry
func NewBaseOnCollisionDestroy() *OnCollisionDestroy {
	return &OnCollisionDestroy{
		groups: []string{},
	}
}

// returns the groups configured for destroying the gameobject on collision
func (ocd *OnCollisionDestroy) GetGroups() []string {
	return ocd.groups
}

// Returns the name of the component
func (ocd *OnCollisionDestroy) GetComponentName() string {
	return base.ComponentName_OnCollisionDestroy
}

// Returns a snapshot of the complete data stored in the component
func (ocd *OnCollisionDestroy) GetComponentDetails() models.ComponentDetails {
	data := onCollisionDestroyJSON{
		Groups: ocd.groups,
	}
	byteData, _ := json.Marshal(data)
	return models.ComponentDetails{
		Name: ocd.GetComponentName(),
		Data: json.RawMessage(byteData),
	}
}

// Build component from provided details
func (ocd *OnCollisionDestroy) BuildFromDetails(data json.RawMessage) error {
	var componentData onCollisionDestroyJSON
	err := json.Unmarshal(data, &componentData)
	if err != nil {
		return err
	}

	if componentData.Groups == nil {
		return ErrGroupsListNotFound
	}

	ocd.groups = componentData.Groups

	return nil
}

// no interaction possible
func (ocd *OnCollisionDestroy) HandlesInput(input string) bool {
	return false
}

var _ models.Component = &OnCollisionDestroy{}
