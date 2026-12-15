package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/input"
	"github.com/stretchr/testify/require"
)

func setupFileBasedProject(t *testing.T) (*FileBasedProject, string) {
	t.Helper()

	root := t.TempDir()
	return NewFileBasedProject(root, component.NewComponentRegistry(&input.InputMapping{})), root
}

func TestFileBasedProject_InitializeProject(t *testing.T) {
	project, root := setupFileBasedProject(t)

	if err := project.InitializeProject("Test Project"); err != nil {
		t.Fatalf("InitializeProject() error = %v", err)
	}

	sceneData, err := os.ReadFile(filepath.Join(root, GameFile)) // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
	if err != nil {
		t.Fatalf("failed to read scene file: %v", err)
	}

	if string(sceneData) != "[]" {
		t.Errorf("scene content = %q, want %q", sceneData, "[]")
	}

	projectData, err := os.ReadFile(filepath.Join(root, projectFile)) // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
	if err != nil {
		t.Fatalf("failed to read project file: %v", err)
	}

	var details ProjectDetails
	if err := json.Unmarshal(projectData, &details); err != nil {
		t.Fatalf("failed to unmarshal project details: %v", err)
	}

	if details.ID == "" {
		t.Error("project ID should not be empty")
	}

	if details.Name != "Test Project" {
		t.Errorf("project name = %q, want %q", details.Name, "Test Project")
	}

	if details.SchemaVersion != 1 {
		t.Errorf("schema version = %d, want 1", details.SchemaVersion)
	}

	if details.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}

	if details.LastOpenedAt.IsZero() {
		t.Error("LastOpenedAt should not be zero")
	}

	if !details.CreatedAt.Equal(details.LastOpenedAt) {
		t.Error("CreatedAt and LastOpenedAt should be equal during initialization")
	}
}

func TestFileBasedProject_ListScenes(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(t *testing.T, root string)
		wantErr    bool
		wantScenes int
	}{
		{
			name: "scene exists",
			setup: func(t *testing.T, root string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(root, GameFile), []byte("[]"), 0600); err != nil { // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
					t.Fatal(err)
				}
			},
			wantScenes: 1,
		},
		{
			name:    "scene missing",
			setup:   func(t *testing.T, root string) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project, root := setupFileBasedProject(t)
			tt.setup(t, root)

			resp, err := project.ListScenes()

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			if len(resp.Scenes) != tt.wantScenes {
				t.Fatalf("scene count = %d, want %d", len(resp.Scenes), tt.wantScenes)
			}

			if resp.Scenes[0].Name != "scene" {
				t.Errorf("scene name = %q, want %q", resp.Scenes[0].Name, "scene")
			}

			if resp.Scenes[0].Parent != "" {
				t.Errorf("scene parent = %q, want empty", resp.Scenes[0].Parent)
			}
		})
	}
}

func TestFileBasedProject_ValidateProject(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T, root string)
		wantErr bool
	}{
		{
			name: "valid project",
			setup: func(t *testing.T, root string) {
				t.Helper()

				project := NewFileBasedProject(root, nil)
				if err := project.InitializeProject("Test Project"); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "project metadata missing",
			setup: func(t *testing.T, root string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(root, GameFile), []byte("[]"), 0600); err != nil { // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
					t.Fatal(err)
				}
			},
			wantErr: true,
		},
		{
			name: "invalid project metadata",
			setup: func(t *testing.T, root string) {
				t.Helper()

				if err := os.WriteFile(filepath.Join(root, projectFile), []byte("{invalid json"), 0600); err != nil { // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
					t.Fatal(err)
				}

				if err := os.WriteFile(filepath.Join(root, GameFile), []byte("[]"), 0600); err != nil { // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
					t.Fatal(err)
				}
			},
			wantErr: true,
		},
		{
			name: "scene file missing",
			setup: func(t *testing.T, root string) {
				t.Helper()

				details := ProjectDetails{
					ID:            "test-id",
					Name:          "Test Project",
					SchemaVersion: 1,
				}

				data, err := json.Marshal(details)
				if err != nil {
					t.Fatal(err)
				}

				if err := os.WriteFile(filepath.Join(root, projectFile), data, 0600); err != nil { // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
					t.Fatal(err)
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project, root := setupFileBasedProject(t)
			tt.setup(t, root)

			err := project.ValidateProject()

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestFileBasedProject_LoadGameSceneByParentAndName(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T, root string)
		wantErr bool
	}{
		{
			name: "load empty scene",
			setup: func(t *testing.T, root string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(root, GameFile), []byte("[]"), 0600); err != nil { // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
					t.Fatal(err)
				}
			},
		},
		{
			name:    "scene missing",
			setup:   func(t *testing.T, root string) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project, root := setupFileBasedProject(t)
			tt.setup(t, root)

			gameScene, err := project.LoadGameSceneByParentAndName("", "scene")

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			if gameScene == nil {
				t.Fatal("expected a game scene, got nil")
			}
		})
	}
}

func TestFileBasedProject_SaveAndLoadGameScene(t *testing.T) {
	project, root := setupFileBasedProject(t)

	if err := project.InitializeProject("Test Project"); err != nil {
		t.Fatalf("InitializeProject() error = %v", err)
	}

	gameScene, err := project.LoadGameSceneByParentAndName("", "scene")
	if err != nil {
		t.Fatalf("LoadGameSceneByParentAndName() error = %v", err)
	}

	if err := project.SaveGameSceneByParentAndName("", "scene", gameScene); err != nil {
		t.Fatalf("SaveGameSceneByParentAndName() error = %v", err)
	}

	loadedScene, err := project.LoadGameSceneByParentAndName("", "scene")
	if err != nil {
		t.Fatalf("failed to load saved scene: %v", err)
	}

	if loadedScene == nil {
		t.Fatal("expected a loaded scene, got nil")
	}

	if _, err := os.Stat(filepath.Join(root, GameFile)); err != nil {
		t.Fatalf("scene file does not exist after save: %v", err)
	}
}

func TestFileBasedProject_DeleteProject(t *testing.T) {
	project, root := setupFileBasedProject(t)

	if err := project.InitializeProject("Test Project"); err != nil {
		t.Fatalf("InitializeProject() error = %v", err)
	}

	if err := project.DeleteProject(); err != nil {
		t.Fatalf("DeleteProject() error = %v", err)
	}

	_, err := os.Stat(root)
	if !os.IsNotExist(err) {
		t.Errorf("expected project root to be deleted, stat error = %v", err)
	}
}
