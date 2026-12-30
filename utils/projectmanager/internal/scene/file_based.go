package scene

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
)

const (
	// hardcoded today, will be updated after project structure updates
	GameFile = "game.scene.json"
)

// manages all scene operations on the project
type FileBasedSceneManager struct {
	sceneFolderPath string                       // scenes folder path where all the project scenes are stored
	compRegistry    *component.ComponentRegistry // registry injected to build the gameobjects in the scene
}

func NewFileBasedSceneManager(
	sceneFolderPath string,
	compRegistry *component.ComponentRegistry,
) *FileBasedSceneManager {
	return &FileBasedSceneManager{
		sceneFolderPath: sceneFolderPath,
		compRegistry:    compRegistry,
	}
}

func (fbsm *FileBasedSceneManager) Create() (*GameScene, error) {
	gamePath := filepath.Join(fbsm.sceneFolderPath, GameFile)

	now := time.Now()
	defaultSceneJSON := gamesceneJSON{
		SceneMetadata: SceneMetadata{
			ID:        uuid.NewString(),
			Name:      "game-scene",
			CreatedAt: now,
			UpdatedAt: now,
		},
		Gameobjects: []gameobject.GameobjectDetails{},
	}

	data, err := json.Marshal(defaultSceneJSON)
	if err != nil {
		return nil, err
	}

	err = os.WriteFile(gamePath, data, 0644) // #nosec G306 -- Project files are intentionally group/world-readable to support shared project access.
	if err != nil {
		return nil, err
	}
	return defaultSceneJSON.buildGamescene(fbsm.compRegistry)
}

func (fbsm *FileBasedSceneManager) Load() (*GameScene, error) {
	gamePath := filepath.Join(fbsm.sceneFolderPath, GameFile)

	data, err := os.ReadFile(gamePath) // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
	if err != nil {
		return nil, err
	}

	var sceneJSON gamesceneJSON
	err = json.Unmarshal(data, &sceneJSON)
	if err != nil {
		return nil, err
	}

	return sceneJSON.buildGamescene(fbsm.compRegistry)
}

func (fbsm *FileBasedSceneManager) Save(updatedScene *GameScene) error {
	updatedScene.metadata.UpdatedAt = time.Now()
	sceneJSON := updatedScene.getGamesceneDetails()

	data, err := json.Marshal(sceneJSON)
	if err != nil {
		return err
	}
	gamePath := filepath.Join(fbsm.sceneFolderPath, GameFile)

	return os.WriteFile(gamePath, data, 0644) // #nosec G304 G306 -- Path is constructed from validated project data; permissions intentionally allow shared project access.
}

func (fbsm *FileBasedSceneManager) Validate() error {
	gamePath := filepath.Join(fbsm.sceneFolderPath, GameFile)
	info, err := os.Stat(gamePath)
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("scene path is not a regular file")
	}

	return nil
}

var _ SceneManager = &FileBasedSceneManager{}
