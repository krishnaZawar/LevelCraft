package component

import (
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/basecomp"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/collision"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/movement"
	"github.com/krishnaZawar/LevelCraft/utils/input"
	"github.com/stretchr/testify/assert"
)

func Test_NewComponentRegistry(t *testing.T) {
	mapping := &input.InputMapping{}
	compRegistry := NewComponentRegistry(mapping)

	expectedRegistrySize := 8
	assert.Equal(t, expectedRegistrySize, compRegistry.Size())

	var expected models.Component
	var factory models.ComponentFactory
	factory, ok := compRegistry.GetComponent(base.ComponentName_Transform)
	comp := factory()
	expected = basecomp.NewBaseTransform()
	assert.Equal(t, true, ok)
	assert.Equal(t, expected, comp)

	factory, ok = compRegistry.GetComponent(base.ComponentName_Color)
	comp = factory()
	expected = basecomp.NewBaseColor()
	assert.Equal(t, true, ok)
	assert.Equal(t, expected, comp)

	factory, ok = compRegistry.GetComponent(base.ComponentName_InputMovement)
	comp = factory()
	expected = movement.NewBaseInputMovement(mapping)
	assert.Equal(t, true, ok)
	assert.Equal(t, expected, comp)

	factory, ok = compRegistry.GetComponent(base.ComponentName_ObjectFollow)
	comp = factory()
	expected = movement.NewBaseObjectFollow()
	assert.Equal(t, true, ok)
	assert.Equal(t, expected, comp)

	factory, ok = compRegistry.GetComponent(base.ComponentName_Collider)
	comp = factory()
	expected = collision.NewBaseCollider()
	assert.Equal(t, true, ok)
	assert.Equal(t, expected, comp)

	factory, ok = compRegistry.GetComponent(base.ComponentName_OnCollisionDestroy)
	comp = factory()
	expected = collision.NewBaseOnCollisionDestroy()
	assert.Equal(t, true, ok)
	assert.Equal(t, expected, comp)

	factory, ok = compRegistry.GetComponent(base.ComponentName_OnCollisionDamage)
	comp = factory()
	expected = collision.NewBaseOnCollisionDamage()
	assert.Equal(t, true, ok)
	assert.Equal(t, expected, comp)

	factory, ok = compRegistry.GetComponent(base.ComponentName_Health)
	comp = factory()
	expected = basecomp.NewBaseHealth()
	assert.Equal(t, true, ok)
	assert.Equal(t, expected, comp)
}
