package projectmanager

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/project"
)

const (
	validProjectNameRegex = "^[A-Za-z][A-Za-z0-9._-]{0,254}$"
)

func validateProjectName(name string) error {
	matched, err := regexp.MatchString(validProjectNameRegex, name)
	if err != nil {
		return err
	}
	if !matched {
		return fmt.Errorf("error: projectName does not follow regexp pattern, projectName: %s", name)
	}

	return nil
}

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
	if err := validateProjectName(name); err != nil {
		return nil, err
	}
	projectPath := filepath.Join(path, name)
	err := os.Mkdir(projectPath, 0750)
	if err != nil {
		return nil, err
	}

	projectHandle := project.NewFileBasedProject(
		projectPath, fbpm.compRegistry,
	)

	err = projectHandle.InitializeProject(name)
	if err != nil {
		// cleanup the unsuccessful project
		delErr := fbpm.DeleteProject(projectPath)
		if delErr != nil {
			return nil, fmt.Errorf("creation and cleanup both failed: cleanupErr: %w creationErr: %w", delErr, err)
		}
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

func (fbpm *FileBasedProjectManager) DeleteProject(path string) error {
	return os.RemoveAll(path)
}

var _ ProjectManager = &FileBasedProjectManager{}
