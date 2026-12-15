package projectmanager

import (
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/project"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/scene"
)

type ProjectManager interface {
	CreateProject(path string, name string) (project.Project, error)
	LoadProject(path string) (project.Project, error)
}

type Project = project.Project

const (
	GameFile = project.GameFile
)

type GameScene = scene.GameScene
