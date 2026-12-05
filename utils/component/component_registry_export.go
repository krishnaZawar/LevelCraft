package component

import (
	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/basecomp"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/collision"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/movement"
	"github.com/krishnaZawar/LevelCraft/utils/input"
)

type ComponentRegistry = models.ComponentRegistry

// contains the registry object registered with all the components base copies
func NewComponentRegistry(inputMapping *input.InputMapping) *models.ComponentRegistry {
	compRegistry := models.NewComponentRegistry()
	compRegistry.Register(base.ComponentName_Transform, func() models.Component {
		return basecomp.NewBaseTransform()
	})
	compRegistry.Register(base.ComponentName_Color, func() models.Component {
		return basecomp.NewBaseColor()
	})
	compRegistry.Register(base.ComponentName_InputMovement, func() models.Component {
		return movement.NewBaseInputMovement(inputMapping)
	})
	compRegistry.Register(base.ComponentName_ObjectFollow, func() models.Component {
		return movement.NewBaseObjectFollow()
	})
	compRegistry.Register(base.ComponentName_Collider, func() models.Component {
		return collision.NewBaseCollider()
	})
	compRegistry.Register(base.ComponentName_OnCollisionDestroy, func() models.Component {
		return collision.NewBaseOnCollisionDestroy()
	})
	compRegistry.Register(base.ComponentName_OnCollisionDamage, func() models.Component {
		return collision.NewBaseOnCollisionDamage()
	})
	compRegistry.Register(base.ComponentName_Health, func() models.Component {
		return basecomp.NewBaseHealth()
	})

	return compRegistry
}
