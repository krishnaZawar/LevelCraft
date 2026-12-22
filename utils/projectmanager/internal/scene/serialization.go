package scene

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
)

// builds the gamescene from the gamesceneJSON
func BuildGamesceneFromDetails(
	data []byte,
	compRegistry *component.ComponentRegistry,
) (*GameScene, error) {
	var details []gameobject.GameobjectDetails
	err := json.Unmarshal(data, &details)
	if err != nil {
		return nil, err
	}

	gameobjects := map[string]*gameobject.Gameobject{}
	order := []string{}
	for _, objData := range details {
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
		order = append(order, objData.Id)
	}
	// the file's order is the scene's order, so reopening a project lays the
	// objects out the way they were saved
	gamescene := &GameScene{
		Gameobjects: gameobjects,
		Order:       order,
	}

	return gamescene, nil
}

// builds gamesceneJSON from the gamescene
func BuildDetailsFromGamescene(scene *GameScene) ([]byte, error) {
	if scene == nil {
		return nil, errors.New("error: nil gamescene passed")
	}
	gameobjects := []gameobject.GameobjectDetails{}

	for _, obj := range scene.ObjectsInOrder() {
		gameobjects = append(gameobjects, obj.GetGameobjectDetails())
	}

	data, err := json.Marshal(gameobjects)
	if err != nil {
		return nil, err
	}

	return data, nil
}
