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
}

// Interface used by the consumers to perform project level operations
type Project interface {
	// initializes the project with the base structure and default details
	InitializeProject(name string) error
	// validates the base project structure and the project metadata details it holds
	ValidateProject() error
	// get the sceneManager to perform scene operations on this project
	GetSceneManager() scene.SceneManager
}
