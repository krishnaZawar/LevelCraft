package component

import (
	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/basecomp"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/collision"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/models"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/movement"
	"github.com/krishnaZawar/LevelCraft/utils/input"
)

// holds the list of all the components that will be used by the editor to display all the components available
var (
	ComponentList = []string{
		base.ComponentName_Transform,
		base.ComponentName_Color,
		base.ComponentName_InputMovement,
		base.ComponentName_Collider,
		base.ComponentName_ObjectFollow,
		base.ComponentName_OnCollisionDestroy,
		base.ComponentName_Health,
		base.ComponentName_OnCollisionDamage,
	}
)

type Component = models.Component
type ComponentDetails = models.ComponentDetails

type Transform = basecomp.Transform

func NewTransform(x, y, w, h float64) *Transform {
	return basecomp.NewTransform(x, y, w, h)
}

type Color = basecomp.Color

func NewColor(r, g, b, a int) *Color {
	return basecomp.NewColor(r, g, b, a)
}

type InputMovement = movement.InputMovement

func NewInputMovement(inputmapping *input.InputMapping, speed float64) *movement.InputMovement {
	return movement.NewInputMovement(inputmapping, speed)
}

type ObjectFollow = movement.ObjectFollow

func NewObjectFollow(speed float64, objectID string, stopDist float64) *movement.ObjectFollow {
	return movement.NewObjectFollow(speed, objectID, stopDist)
}

type Collider = collision.Collider

func NewCollider(immovable bool) *Collider {
	return collision.NewCollider(immovable)
}

type OnCollisionDestroy = collision.OnCollisionDestroy
type OnCollisionDamage = collision.OnCollisionDamage

type Health = basecomp.Health

func NewHealth(health int) *basecomp.Health {
	return basecomp.NewHealth(health)
}
