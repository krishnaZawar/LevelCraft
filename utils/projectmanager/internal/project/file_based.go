package project

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/scene"
)

const (
	// root level folders that separate the details based on resource types
	projectMetadataFolder = ".levelcraft"
	projectScenesFolder   = "scenes"

	projectMetadataFile = "project.json"
)

// Project Handle to manage file based desktop projects
type FileBasedProject struct {
	projectRoot  string                       // absolute filepath of the project root
	compRegistry *component.ComponentRegistry // injected compRegistry to build the gamescene
}

func NewFileBasedProject(
	projectRoot string,
	compRegistry *component.ComponentRegistry,
) *FileBasedProject {
	return &FileBasedProject{
		projectRoot:  projectRoot,
		compRegistry: compRegistry,
	}
}

func (fbp *FileBasedProject) InitializeProject(name string) error {
	// create the project metadata folder
	projectMetadataFolderPath := fbp.getProjectMetadataFolderPath()
	if err := os.Mkdir(projectMetadataFolderPath, 0750); err != nil {
		return err
	}

	// write the project metadata
	now := time.Now()
	projectDetails := ProjectDetails{
		ID:            uuid.NewString(),
		Name:          name,
		SchemaVersion: 1,
		CreatedAt:     now,
	}
	projectData, err := json.Marshal(projectDetails)
	if err != nil {
		return err
	}
	projectFilePath := filepath.Join(projectMetadataFolderPath, projectMetadataFile)
	err = os.WriteFile(projectFilePath, projectData, 0644) // #nosec G306 -- Project files are intentionally group/world-readable to support shared project access.
	if err != nil {
		return err
	}

	// create the scenes folder
	sceneFolderPath := fbp.getSceneFolderPath()
	if err := os.Mkdir(sceneFolderPath, 0750); err != nil {
		return err
	}
	// initialize the game scenes for the project
	sceneManager := fbp.GetSceneManager()
	_, err = sceneManager.Create()
	return err
}

func (fbp *FileBasedProject) ValidateProject() error {
	// validate project metadata folder exists
	projectMetadataFolderPath := fbp.getProjectMetadataFolderPath()
	info, err := os.Stat(projectMetadataFolderPath)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("ProjectError: the \".levelcraft\" is not a folder")
	}

	// validate the project metadata file
	projectFilePath := filepath.Join(projectMetadataFolderPath, projectMetadataFile)
	data, err := os.ReadFile(projectFilePath) // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
	if err != nil {
		return err
	}
	var details ProjectDetails
	err = json.Unmarshal(data, &details)
	if err != nil {
		return err
	}

	// validate the scenes
	sceneManager := fbp.GetSceneManager()
	return sceneManager.Validate()
}

func (fbp *FileBasedProject) GetSceneManager() scene.SceneManager {
	return scene.NewFileBasedSceneManager(
		fbp.getSceneFolderPath(), fbp.compRegistry,
	)
}

func (fbp *FileBasedProject) getProjectMetadataFolderPath() string {
	return filepath.Join(fbp.projectRoot, projectMetadataFolder)
}

func (fbp *FileBasedProject) getSceneFolderPath() string {
	return filepath.Join(fbp.projectRoot, projectScenesFolder)
}

var _ Project = &FileBasedProject{}
