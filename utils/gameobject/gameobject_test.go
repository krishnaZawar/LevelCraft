package gameobject

import (
	"encoding/json"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/input"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	componentName = "component"
)

type ValueMockComponent struct{}

func (ValueMockComponent) GetComponentName() string {
	return "value-component"
}

func (ValueMockComponent) GetComponentDetails() component.ComponentDetails {
	return component.ComponentDetails{Name: "value-component"}
}

func (ValueMockComponent) BuildFromDetails(json.RawMessage) error {
	return nil
}

func (ValueMockComponent) HandlesInput(string) bool {
	return false
}

type MockComponent struct {
	mockGetComponentName    func() string
	mockGetComponentDetails func() component.ComponentDetails
	mockBuildFromDetails    func(json.RawMessage) error
	mockHandlesInput        func(string) bool
}

func (mc *MockComponent) GetComponentName() string {
	return mc.mockGetComponentName()
}
func (mc *MockComponent) GetComponentDetails() component.ComponentDetails {
	return mc.mockGetComponentDetails()
}
func (mc *MockComponent) BuildFromDetails(data json.RawMessage) error {
	return mc.mockBuildFromDetails(data)
}
func (mc *MockComponent) HandlesInput(input string) bool {
	return mc.mockHandlesInput(input)
}

var (
	comp = &MockComponent{
		mockGetComponentName: func() string {
			return componentName
		},
		mockGetComponentDetails: func() component.ComponentDetails {
			return component.ComponentDetails{
				Name: componentName,
				Data: json.RawMessage(`{
					"field1" : "val1",
					"field2": {
						"field: "val"
					}
				}`),
			}
		},
		mockBuildFromDetails: func(data json.RawMessage) error {
			return nil
		},
		mockHandlesInput: func(input string) bool {
			return false
		},
	}

	registry = component.NewComponentRegistry(&input.InputMapping{})
)

func Test_NewGameobject(t *testing.T) {
	obj := NewGameobject(registry)

	assert.Equal(t, DefaultGameobjectName, obj.GetName())
	assert.Equal(t, DefaultGameobjectGroup, obj.GetGroup())

	name, group := "name", "group"

	obj.SetGroup(group)
	obj.SetName(name)

	assert.Equal(t, name, obj.GetName())
	assert.Equal(t, group, obj.GetGroup())
}

func Test_NewGameobjectWithID(t *testing.T) {
	obj := NewGameobjectWithID("123", registry)

	assert.Equal(t, "123", obj.GetID())
	assert.Equal(t, DefaultGameobjectName, obj.GetName())
	assert.Equal(t, DefaultGameobjectGroup, obj.GetGroup())
}

func Test_AddComponent(t *testing.T) {
	obj := NewGameobject(registry)

	t.Run("when nil component is passed", func(t *testing.T) {
		err := obj.AddComponent(nil)
		require.Error(t, err)
	})

	t.Run("when typed nil pointer is passed", func(t *testing.T) {
		var nilComp *MockComponent
		err := obj.AddComponent(nilComp)
		require.Error(t, err)
	})

	t.Run("when non-pointer component is passed", func(t *testing.T) {
		err := obj.AddComponent(ValueMockComponent{})
		require.Error(t, err)
	})

	t.Run("when component does not exist", func(t *testing.T) {
		err := obj.AddComponent(comp)
		require.NoError(t, err)

		val, ok := obj.GetComponent(comp.GetComponentName())
		assert.Equal(t, true, ok)
		assert.Equal(t, comp, val)
	})

	t.Run("when component exists", func(t *testing.T) {
		err := obj.AddComponent(comp)
		require.Error(t, err)
	})
}

func Test_RemoveComponent(t *testing.T) {
	obj := NewGameobject(registry)
	err := obj.AddComponent(comp)
	require.NoError(t, err)
	t.Run("delete non existent component", func(t *testing.T) {
		obj.RemoveComponent("")
		val, ok := obj.GetComponent(comp.GetComponentName())
		assert.Equal(t, true, ok)
		assert.Equal(t, comp, val)
	})
	t.Run("delete existing component", func(t *testing.T) {
		obj.RemoveComponent(comp.GetComponentName())
		_, ok := obj.GetComponent(comp.GetComponentName())
		assert.Equal(t, false, ok)
	})
}

func Test_GetComponent(t *testing.T) {
	obj := NewGameobject(registry)

	t.Run("when component does not exist", func(t *testing.T) {
		val, ok := obj.GetComponent(comp.GetComponentName())
		assert.Equal(t, false, ok)
		assert.Nil(t, val)
	})

	t.Run("when component exists", func(t *testing.T) {
		err := obj.AddComponent(comp)
		require.NoError(t, err)

		val, ok := obj.GetComponent(comp.GetComponentName())
		assert.Equal(t, true, ok)
		assert.Equal(t, comp, val)
	})
}

func Test_ListComponents(t *testing.T) {
	obj := NewGameobject(registry)

	t.Run("no components", func(t *testing.T) {
		list := obj.ListComponents()
		assert.Equal(t, []component.Component{}, list)
	})

	t.Run("when components present", func(t *testing.T) {
		err := obj.AddComponent(comp)
		require.NoError(t, err)

		list := obj.ListComponents()
		assert.Equal(t, []component.Component{comp}, list)
	})
}

func Test_BuildFromDetails(t *testing.T) {
	t.Run("no duplicate component details", func(t *testing.T) {
		obj := NewGameobject(registry)
		obj.registry = registry

		id := obj.GetID()
		name, group := "name", "group"

		var comp component.Component = component.NewTransform(100, 100, 100, 100)

		data := GameobjectDetails{
			Id:    obj.GetID(),
			Name:  name,
			Group: group,
			Components: []component.ComponentDetails{
				comp.GetComponentDetails(),
			},
		}

		err := obj.BuildFromDetails(data)
		assert.Nil(t, err)

		objComp, found := obj.GetComponent(base.ComponentName_Transform)

		assert.Equal(t, true, found)
		assert.Equal(t, id, obj.GetID())
		assert.Equal(t, name, obj.GetName())
		assert.Equal(t, group, obj.GetGroup())
		assert.Equal(t, 1, len(obj.components))
		assert.Equal(t, comp.GetComponentDetails(), objComp.GetComponentDetails())
	})

	t.Run("duplicate component details", func(t *testing.T) {
		obj := NewGameobject(registry)
		obj.registry = registry

		name, group := "name", "group"

		var comp component.Component = component.NewTransform(100, 100, 100, 100)

		data := GameobjectDetails{
			Id:    obj.GetID(),
			Name:  name,
			Group: group,
			Components: []component.ComponentDetails{
				comp.GetComponentDetails(),
				comp.GetComponentDetails(),
			},
		}

		err := obj.BuildFromDetails(data)
		require.Error(t, err)

		compList := obj.ListComponents()
		assert.Equal(t, 0, len(compList))
	})

	t.Run("nil registry passed", func(t *testing.T) {
		obj := NewGameobject(nil)

		name, group := "name", "group"

		var comp component.Component = component.NewTransform(100, 100, 100, 100)

		data := GameobjectDetails{
			Id:    obj.GetID(),
			Name:  name,
			Group: group,
			Components: []component.ComponentDetails{
				comp.GetComponentDetails(),
				comp.GetComponentDetails(),
			},
		}

		err := obj.BuildFromDetails(data)
		require.Error(t, err)

		compList := obj.ListComponents()
		assert.Equal(t, 0, len(compList))
	})

	t.Run("id corrupted", func(t *testing.T) {
		obj := NewGameobject(nil)

		name, group := "name", "group"

		var comp component.Component = component.NewTransform(100, 100, 100, 100)

		data := GameobjectDetails{
			Id:    obj.GetID() + "seed",
			Name:  name,
			Group: group,
			Components: []component.ComponentDetails{
				comp.GetComponentDetails(),
				comp.GetComponentDetails(),
			},
		}

		err := obj.BuildFromDetails(data)
		require.Error(t, err)

		compList := obj.ListComponents()
		assert.Equal(t, 0, len(compList))
	})
}
func Test_GetGameobjectDetails(t *testing.T) {
	obj := NewGameobject(registry)

	name, group := "name", "group"
	obj.SetGroup(group)
	obj.SetName(name)

	err := obj.AddComponent(comp)
	require.NoError(t, err)

	data := obj.GetGameobjectDetails()

	/*
		expected result:

		map[
			components:list[
				map[
					field1:val1
					field2:map[field:val]
				]
			]
			group:group
			id:7376d80e-12d1-4465-bdd4-8c788e603e45
			name:name
		]
	*/
	compData := comp.GetComponentDetails()
	expectedData := GameobjectDetails{
		Id:    obj.GetID(),
		Name:  name,
		Group: group,
		Components: []component.ComponentDetails{
			compData,
		},
	}

	assert.Equal(t, data, expectedData)
}

// A map has no order and Go randomises ranging over one, so these cover the
// guarantee the panel depends on: an object reports its components the same
// way every time, and only adding or removing changes that.
func Test_ComponentOrderIsStable(t *testing.T) {
	names := func(obj *Gameobject) []string {
		out := []string{}
		for _, details := range obj.GetGameobjectDetails().Components {
			out = append(out, details.Name)
		}
		return out
	}

	build := func(t *testing.T) *Gameobject {
		t.Helper()
		obj := NewGameobject(registry)
		for _, comp := range []component.Component{
			component.NewTransform(1, 2, 3, 4),
			component.NewColor(1, 2, 3, 4),
			component.NewCollider(false),
			component.NewHealth(10),
		} {
			require.NoError(t, obj.AddComponent(comp))
		}
		return obj
	}

	t.Run("components come back in the order they were added", func(t *testing.T) {
		assert.Equal(t, []string{"Transform", "Color", "Collider", "Health"}, names(build(t)))
	})

	t.Run("repeated reads do not reshuffle", func(t *testing.T) {
		obj := build(t)
		first := names(obj)
		for range 20 {
			assert.Equal(t, first, names(obj))
		}
	})

	t.Run("two objects built the same way agree", func(t *testing.T) {
		assert.Equal(t, names(build(t)), names(build(t)))
	})

	t.Run("removing one leaves the rest in place", func(t *testing.T) {
		obj := build(t)
		obj.RemoveComponent("Color")
		assert.Equal(t, []string{"Transform", "Collider", "Health"}, names(obj))
	})

	t.Run("removing something absent changes nothing", func(t *testing.T) {
		obj := build(t)
		obj.RemoveComponent("InputMovement")
		assert.Equal(t, []string{"Transform", "Color", "Collider", "Health"}, names(obj))
	})

	t.Run("re-adding puts it at the end rather than its old place", func(t *testing.T) {
		obj := build(t)
		obj.RemoveComponent("Transform")
		require.NoError(t, obj.AddComponent(component.NewTransform(1, 2, 3, 4)))
		assert.Equal(t, []string{"Color", "Collider", "Health", "Transform"}, names(obj))
	})

	t.Run("a rejected duplicate does not appear twice", func(t *testing.T) {
		obj := build(t)
		require.Error(t, obj.AddComponent(component.NewColor(9, 9, 9, 9)))
		assert.Equal(t, []string{"Transform", "Color", "Collider", "Health"}, names(obj))
	})

	t.Run("loading details keeps the order they were written in", func(t *testing.T) {
		source := build(t)
		rebuilt := NewGameobjectWithID(source.GetID(), registry)
		require.NoError(t, rebuilt.BuildFromDetails(source.GetGameobjectDetails()))
		assert.Equal(t, names(source), names(rebuilt))
	})
}
