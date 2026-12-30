package scene

import (
	"fmt"
	"time"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
)

// stores the scene related metadata
type SceneMetadata struct {
	ID        string    `json:"id"`        // unique id of the scene
	Name      string    `json:"name"`      // name of the scene
	CreatedAt time.Time `json:"createdAt"` // created time of the scene
	UpdatedAt time.Time `json:"updatedAt"` // last updated time of the scene
}

// Live mutable gamescene returned to consumers
type GameScene struct {
	metadata SceneMetadata // metadata stored for that scene
	// stored as map[id] -> gameobject for fast access
	Gameobjects map[string]*gameobject.Gameobject // holds the gameobjects for the gamescene
}

// builds the DTO object that will be persisted
func (gs *GameScene) getGamesceneDetails() gamesceneJSON {
	objs := []gameobject.GameobjectDetails{}
	for _, obj := range gs.Gameobjects {
		objs = append(objs, obj.GetGameobjectDetails())
	}
	return gamesceneJSON{
		SceneMetadata: gs.metadata,
		Gameobjects:   objs,
	}
}

// the intermediary that is used to persist the gamescene
type gamesceneJSON struct {
	SceneMetadata
	Gameobjects []gameobject.GameobjectDetails `json:"gameobjects"`
}

// builds the gamescene from the intermediary
func (gsj gamesceneJSON) buildGamescene(compRegistry *component.ComponentRegistry) (*GameScene, error) {
	gameobjects := map[string]*gameobject.Gameobject{}
	for _, objData := range gsj.Gameobjects {
		_, found := gameobjects[objData.Id]
		if found {
			return nil, fmt.Errorf("SceneError: duplicate objectIDs found in the scene")
		}
		obj := gameobject.NewGameobjectWithID(objData.Id, compRegistry)
		err := obj.BuildFromDetails(objData)
		if err != nil {
			return nil, err
		}
		gameobjects[objData.Id] = obj
	}
	gamescene := &GameScene{
		metadata:    gsj.SceneMetadata,
		Gameobjects: gameobjects,
	}

	return gamescene, nil
}
