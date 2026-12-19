package scene

import (
	"sort"

	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
)

// Live mutable gamescene returned to consumers
type GameScene struct {
	// stored as map[id] -> gameobject for fast access
	Gameobjects map[string]*gameobject.Gameobject // holds the gameobjects for the gamescene
	// the order the objects belong in. The map above has none of its own, and
	// ranging over one is deliberately randomised in Go, so this is what keeps
	// the scene reporting and saving its objects the same way every time.
	Order []string
}

// Adds an object to the scene, at the end of the current order
func (s *GameScene) AddGameobject(obj *gameobject.Gameobject) {
	if s.Gameobjects == nil {
		s.Gameobjects = map[string]*gameobject.Gameobject{}
	}
	id := obj.GetID()
	if _, exists := s.Gameobjects[id]; !exists {
		s.Order = append(s.Order, id)
	}
	s.Gameobjects[id] = obj
}

// Removes an object from the scene and from the order
func (s *GameScene) RemoveGameobject(id string) {
	if _, exists := s.Gameobjects[id]; !exists {
		return
	}
	delete(s.Gameobjects, id)
	for i, existing := range s.Order {
		if existing == id {
			s.Order = append(s.Order[:i], s.Order[i+1:]...)
			break
		}
	}
}

// Returns the scene's objects in order.
//
// Anything held by the scene but missing from Order is appended by id, so a
// GameScene assembled without an order still reads back the same every time
// rather than falling back to map iteration.
func (s *GameScene) ObjectsInOrder() []*gameobject.Gameobject {
	objs := []*gameobject.Gameobject{}
	seen := map[string]bool{}
	for _, id := range s.Order {
		if obj, ok := s.Gameobjects[id]; ok && !seen[id] {
			objs = append(objs, obj)
			seen[id] = true
		}
	}
	missing := []string{}
	for id := range s.Gameobjects {
		if !seen[id] {
			missing = append(missing, id)
		}
	}
	sort.Strings(missing)
	for _, id := range missing {
		objs = append(objs, s.Gameobjects[id])
	}
	return objs
}
