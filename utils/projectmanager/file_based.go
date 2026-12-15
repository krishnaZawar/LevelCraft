package projectmanager

import (
	"os"
	"path/filepath"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/project"
)

// ProjectManager Handle to manage file based desktop projects
type FileBasedProjectManager struct {
	compRegistry *component.ComponentRegistry // injected compRegistry to build the gamescene
}

func NewFileBasedProjectManager(compRegistry *component.ComponentRegistry) *FileBasedProjectManager {
	return &FileBasedProjectManager{
		compRegistry: compRegistry,
	}
}

func (fbpm *FileBasedProjectManager) CreateProject(path string, name string) (project.Project, error) {
	projectPath := filepath.Join(path, name)
	err := os.Mkdir(projectPath, 0755)
	if err != nil {
		return nil, err
	}

	projectHandle := project.NewFileBasedProject(
		projectPath, fbpm.compRegistry,
	)

	err = projectHandle.InitializeProject(name)
	if err != nil {
		// cleanup the unsuccessful project
		projectHandle.DeleteProject()
		return nil, err
	}

	return projectHandle, nil
}

func (fbpm *FileBasedProjectManager) LoadProject(path string) (project.Project, error) {
	projectHandle := project.NewFileBasedProject(
		path, fbpm.compRegistry,
	)
	err := projectHandle.ValidateProject()
	if err != nil {
		return nil, err
	}
	return projectHandle, nil
}

var _ ProjectManager = &FileBasedProjectManager{}
