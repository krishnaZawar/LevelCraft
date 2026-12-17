package project

import (
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/inputmanager"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager"
)

var activeProject projectmanager.Project

func LoadProject(path string) error {
	compRegistry := component.NewComponentRegistry(inputmanager.GetMapping())
	manager := projectmanager.NewFileBasedProjectManager(compRegistry)
	proj, err := manager.LoadProject(path)
	if err != nil {
		return err
	}
	activeProject = proj
	return nil
}

func GetActiveProject() projectmanager.Project {
	return activeProject
}
