package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/scene"
)

const (
	// hardcoded today, will be updated after project structure updates
	GameFile    = "scene.json"
	projectFile = "project.json"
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

func (fbp *FileBasedProject) ListScenes() (*ListSceneResp, error) {
	gamePath := filepath.Join(fbp.projectRoot, GameFile)
	_, err := os.Stat(gamePath)
	if err != nil {
		return nil, err
	}

	return &ListSceneResp{
		Scenes: []SceneDetails{
			{
				Name:   "scene",
				Parent: "",
			},
		},
	}, nil
}

func (fbp *FileBasedProject) LoadGameSceneByParentAndName(parent string, name string) (*scene.GameScene, error) {
	gamePath := filepath.Join(fbp.projectRoot, GameFile)
	data, err := os.ReadFile(gamePath) // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
	if err != nil {
		return nil, err
	}

	return scene.BuildGamesceneFromDetails(data, fbp.compRegistry)
}

func (fbp *FileBasedProject) SaveGameSceneByParentAndName(parent string, name string, updatedScene *scene.GameScene) error {
	data, err := scene.BuildDetailsFromGamescene(updatedScene)
	if err != nil {
		return err
	}
	gamePath := filepath.Join(fbp.projectRoot, GameFile)

	return os.WriteFile(gamePath, data, 0644) // #nosec G304 G306 -- Path is constructed from validated project data; permissions intentionally allow shared project access.
}

func (fbp *FileBasedProject) InitializeProject(name string) error {
	gamePath := filepath.Join(fbp.projectRoot, GameFile)
	err := os.WriteFile(gamePath, []byte(`[]`), 0644) // #nosec G306 -- Project files are intentionally group/world-readable to support shared project access.
	if err != nil {
		return err
	}
	now := time.Now()
	projectDetails := ProjectDetails{
		ID:            uuid.NewString(),
		Name:          name,
		SchemaVersion: 1,
		CreatedAt:     now,
		LastOpenedAt:  now,
	}
	projectData, err := json.Marshal(projectDetails)
	if err != nil {
		return err
	}
	projectFilePath := filepath.Join(fbp.projectRoot, projectFile)
	return os.WriteFile(projectFilePath, projectData, 0644) // #nosec G306 -- Project files are intentionally group/world-readable to support shared project access.
}

func (fbp *FileBasedProject) DeleteProject() error {
	return os.RemoveAll(fbp.projectRoot)
}

func (fbp *FileBasedProject) ValidateProject() error {
	projectFilePath := filepath.Join(fbp.projectRoot, projectFile)
	data, err := os.ReadFile(projectFilePath) // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
	if err != nil {
		return err
	}
	var details ProjectDetails
	err = json.Unmarshal(data, &details)
	if err != nil {
		return err
	}
	gamePath := filepath.Join(fbp.projectRoot, GameFile)
	_, err = os.Stat(gamePath)
	if err != nil {
		return err
	}
	return nil
}

var _ Project = &FileBasedProject{}
