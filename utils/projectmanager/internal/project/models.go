package project

import (
	"time"

	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/scene"
)

// Holds the project details
type ProjectDetails struct {
	ID            string    `json:"id"`            // id of the project
	Name          string    `json:"name"`          // name of the project
	SchemaVersion int       `json:"schemaVersion"` // version of the project structure and schema, useful for internal resolution
	CreatedAt     time.Time `json:"createdAt"`
	LastOpenedAt  time.Time `json:"lastOpenedAt"`
}

// SceneDetails that would help the user to understand which scene is being used in reference
type SceneDetails struct {
	Name   string `json:"name"`
	Parent string `json:"parent"`
}

// Returns the list of scenes present in the project
type ListSceneResp struct {
	Scenes []SceneDetails `json:"scenes"`
}

// Interface used by the consumers to perform project level operations
type Project interface {
	// lists the scenes present in the project
	ListScenes() (*ListSceneResp, error)
	// loads, validates and returns the mutable gamescene for the consumer to use
	LoadGameSceneByParentAndName(parent string, name string) (*scene.GameScene, error)
	// saves the updated gamescene and udpates metadata accordingly
	SaveGameSceneByParentAndName(parent string, name string, updatedScene *scene.GameScene) error
	// initializes the project with the base structure and default details
	InitializeProject(name string) error
	// delete the project and all its details, can also be used for cleanup on creation failures
	DeleteProject() error
	// validates the base project structure and the project metadata details it holds
	ValidateProject() error
}
