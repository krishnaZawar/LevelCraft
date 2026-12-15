package scene

import (
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
)

// Live mutable gamescene returned to consumers
type GameScene struct {
	// stored as map[id] -> gameobject for fast access
	Gameobjects map[string]*gameobject.Gameobject // holds the gameobjects for the gamescene
}
