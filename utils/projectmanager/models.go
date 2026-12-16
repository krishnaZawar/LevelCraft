package projectmanager

import (
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/project"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/scene"
)

// ProjectManager is used to manage the lifecycle of the project from creation -> opening -> deletion
type ProjectManager interface {
	// creates a new project at the path with name
	CreateProject(path string, name string) (project.Project, error)
	// loads the project from the given path
	LoadProject(path string) (project.Project, error)
	// delete the project and all its details, can also be used for cleanup on creation failures
	DeleteProject(path string) error
	// duplicates the project, these would be different in all senses
	DuplicateProject(path string, name string, proj project.Project) (project.Project, error)
}

type Project = project.Project

const (
	GameFile = project.GameFile
)

type GameScene = scene.GameScene
