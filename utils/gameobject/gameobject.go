package gameobject

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/google/uuid"
	"github.com/krishnaZawar/LevelCraft/utils/component"
)

var (
	ErrExpectedString               = errors.New("GameobjectError: Expected string value")
	ErrComponentsStructureIncorrect = errors.New("GamobjectError: Components structure was incorrect")
	ErrObjectIDCorrupted            = errors.New("GameobjectError: ObjectID was corrupted")
	ErrNilComponentPassed           = errors.New("GameobjectError: nil component passed for addition")
	ErrComponentNotPointer          = errors.New("GameobjectError: the component passed is not of pointer type")
	ErrRegistryNotFound             = errors.New("GameobjectError: component registry not found")

	NewErrComponentNotFound = func(compName string) error {
		return fmt.Errorf("GameobjectError: Component %s not found", compName)
	}
	NewErrDuplicateComponentDetails = func(compName string) error {
		return fmt.Errorf("GameobjectError: Duplicate component details found for %s", compName)
	}
)

const (
	DefaultGameobjectName  = "Gameobject"
	DefaultGameobjectGroup = "Group"
)

// Gameobject is the container that represents an object in the scene.
//
// The main function of the Gameobject is to organize and hold Components of an object together
type Gameobject struct {
	id         string                         // unique identifier of the gameobject
	name       string                         // name of the gameobject
	group      string                         // the group that the gameobject belongs to
	components map[string]component.Component // collection of all the Components held by the gameobject
	// the order components were added in. A map has no order of its own, and
	// ranging over one is deliberately randomised in Go, so without this the
	// object would report its components in a different order on every call.
	componentOrder []string

	registry *component.ComponentRegistry // injected to build the gameobject from details provided
}

// structure of Gameobject used for marshalling and unmarshalling gameobject details and holding object details
// the actual update tasks are done on the Gameobject struct only
type GameobjectDetails struct {
	Id         string                       `json:"id"`
	Name       string                       `json:"name"`
	Group      string                       `json:"group"`
	Components []component.ComponentDetails `json:"components"`
}

func NewGameobject(registry *component.ComponentRegistry) *Gameobject {
	obj := &Gameobject{
		id:             uuid.NewString(),
		components:     make(map[string]component.Component),
		componentOrder: []string{},
		registry:       registry,
	}
	obj.SetName(DefaultGameobjectName)
	obj.SetGroup(DefaultGameobjectGroup)
	return obj
}

func NewGameobjectWithID(id string, registry *component.ComponentRegistry) *Gameobject {
	obj := &Gameobject{
		id:             id,
		components:     make(map[string]component.Component),
		componentOrder: []string{},
		registry:       registry,
	}
	obj.SetName(DefaultGameobjectName)
	obj.SetGroup(DefaultGameobjectGroup)
	return obj
}

// Adds a new Component to the gameobject
//
// Rejects the addition if already a Component of that type resides with the gameobject
func (g *Gameobject) AddComponent(comp component.Component) error {
	if comp == nil {
		return ErrNilComponentPassed
	}
	value := reflect.ValueOf(comp)
	if value.Kind() != reflect.Pointer {
		return ErrComponentNotPointer
	}
	if value.IsNil() {
		return ErrNilComponentPassed
	}
	_, ok := g.components[comp.GetComponentName()]
	if ok {
		return NewErrDuplicateComponentDetails(comp.GetComponentName())
	}
	g.components[comp.GetComponentName()] = comp
	g.componentOrder = append(g.componentOrder, comp.GetComponentName())
	return nil
}

// removes an existing component from the gameobject
func (g *Gameobject) RemoveComponent(name string) {
	if _, ok := g.components[name]; !ok {
		return
	}
	delete(g.components, name)
	for i, existing := range g.componentOrder {
		if existing == name {
			g.componentOrder = append(g.componentOrder[:i], g.componentOrder[i+1:]...)
			break
		}
	}
}

// Returns the requested component
//
// Return values:
//   - component: the actual component if found, else nil
//   - bool: true if component found, else false
func (g *Gameobject) GetComponent(componentName string) (component.Component, bool) {
	comp, ok := g.components[componentName]
	return comp, ok
}

// List all the components the gameobject holds
func (g *Gameobject) ListComponents() []component.Component {
	comps := []component.Component{}
	for _, name := range g.componentOrder {
		comps = append(comps, g.components[name])
	}
	return comps
}

// Returns the all the details of the gameobject
func (g *Gameobject) GetGameobjectDetails() GameobjectDetails {
	componentsData := []component.ComponentDetails{}
	for _, componentName := range g.componentOrder {
		componentsData = append(componentsData, g.components[componentName].GetComponentDetails())
	}
	return GameobjectDetails{
		Id:         g.GetID(),
		Name:       g.GetName(),
		Group:      g.GetGroup(),
		Components: componentsData,
	}
}

// Build gameobject from provided details
func (g *Gameobject) BuildFromDetails(data GameobjectDetails) error {
	if g.id != data.Id {
		return ErrObjectIDCorrupted
	}

	intermediary := &Gameobject{
		components: map[string]component.Component{},
	}

	if g.registry == nil {
		return ErrRegistryNotFound
	}
	for _, compDetails := range data.Components {
		factory, found := g.registry.GetComponent(compDetails.Name)
		if !found {
			return NewErrComponentNotFound(compDetails.Name)
		}
		comp := factory()
		err := comp.BuildFromDetails(compDetails.Data)
		if err != nil {
			return err
		}
		if err := intermediary.AddComponent(comp); err != nil {
			return err
		}
	}

	g.SetName(data.Name)
	g.SetGroup(data.Group)
	g.components = intermediary.components
	g.componentOrder = intermediary.componentOrder

	return nil
}

// Updates the group of the gameobject
func (g *Gameobject) SetGroup(group string) {
	g.group = group
}

// Returns the group the gameobject belongs to
func (g *Gameobject) GetGroup() string {
	return g.group
}

// Updates the name of the gameobject
func (g *Gameobject) SetName(name string) {
	g.name = name
}

// Returns the name of the gameobject
func (g *Gameobject) GetName() string {
	return g.name
}

// returns the ID of the gameobject
func (g *Gameobject) GetID() string {
	return g.id
}
