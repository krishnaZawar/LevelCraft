package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
	"github.com/krishnaZawar/LevelCraft/utils/input"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/scene"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupFileBasedProject(t *testing.T) (*FileBasedProject, string) {
	t.Helper()

	root := t.TempDir()
	registry := component.NewComponentRegistry(&input.InputMapping{})

	return NewFileBasedProject(root, registry), root
}

func writeProjectMetadata(t *testing.T, root string, details ProjectDetails) {
	t.Helper()

	metadataPath := filepath.Join(root, projectMetadataFolder)
	require.NoError(t, os.MkdirAll(metadataPath, 0750))

	data, err := json.Marshal(details)
	require.NoError(t, err)

	require.NoError(t, os.WriteFile(
		filepath.Join(metadataPath, projectMetadataFile),
		data,
		0600,
	))
}

func TestFileBasedProject_InitializeProject(t *testing.T) {
	t.Run("creates project structure", func(t *testing.T) {
		project, root := setupFileBasedProject(t)

		err := project.InitializeProject("Test Project")

		require.NoError(t, err)

		// Verify metadata folder.
		metadataPath := filepath.Join(root, projectMetadataFolder)
		info, err := os.Stat(metadataPath)
		require.NoError(t, err)
		assert.True(t, info.IsDir())

		// Verify project metadata.
		projectData, err := os.ReadFile( // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
			filepath.Join(metadataPath, projectMetadataFile),
		)
		require.NoError(t, err)

		var details ProjectDetails
		require.NoError(t, json.Unmarshal(projectData, &details))

		assert.NotEmpty(t, details.ID)
		assert.Equal(t, "Test Project", details.Name)
		assert.Equal(t, 1, details.SchemaVersion)
		assert.False(t, details.CreatedAt.IsZero())

		// Verify scenes folder.
		scenePath := filepath.Join(root, projectScenesFolder)
		info, err = os.Stat(scenePath)
		require.NoError(t, err)
		assert.True(t, info.IsDir())

		// Verify default scene.
		sceneData, err := os.ReadFile( // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
			filepath.Join(scenePath, scene.GameFile),
		)
		require.NoError(t, err)

		var sceneDetails sceneJSONForTest
		require.NoError(t, json.Unmarshal(sceneData, &sceneDetails))

		assert.NotEmpty(t, sceneDetails.ID)
		assert.Equal(t, "game-scene", sceneDetails.Name)
		assert.Empty(t, sceneDetails.Gameobjects)
		assert.False(t, sceneDetails.CreatedAt.IsZero())
		assert.False(t, sceneDetails.UpdatedAt.IsZero())
	})

	t.Run("returns error when metadata folder already exists", func(t *testing.T) {
		project, root := setupFileBasedProject(t)

		require.NoError(t, os.Mkdir(
			filepath.Join(root, projectMetadataFolder),
			0750,
		))

		err := project.InitializeProject("Test Project")

		require.Error(t, err)
	})

	t.Run("returns error when scene folder already exists", func(t *testing.T) {
		project, root := setupFileBasedProject(t)

		require.NoError(t, os.Mkdir(
			filepath.Join(root, projectScenesFolder),
			0750,
		))

		err := project.InitializeProject("Test Project")

		require.Error(t, err)
	})

	t.Run("creates unique project IDs", func(t *testing.T) {
		project1, root1 := setupFileBasedProject(t)
		project2, root2 := setupFileBasedProject(t)

		require.NoError(t, project1.InitializeProject("Project 1"))
		require.NoError(t, project2.InitializeProject("Project 2"))

		readDetails := func(root string) ProjectDetails {
			data, err := os.ReadFile( // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
				filepath.Join(root, projectMetadataFolder, projectMetadataFile),
			)
			require.NoError(t, err)

			var details ProjectDetails
			require.NoError(t, json.Unmarshal(data, &details))
			return details
		}

		details1 := readDetails(root1)
		details2 := readDetails(root2)

		assert.NotEmpty(t, details1.ID)
		assert.NotEmpty(t, details2.ID)
		assert.NotEqual(t, details1.ID, details2.ID)
	})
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

				project := NewFileBasedProject(
					root,
					component.NewComponentRegistry(&input.InputMapping{}),
				)

				require.NoError(t, project.InitializeProject("Test Project"))
			},
		},
		{
			name: "project metadata folder missing",
			setup: func(t *testing.T, root string) {
				t.Helper()

				require.NoError(t, os.Mkdir(
					filepath.Join(root, projectScenesFolder),
					0750,
				))
			},
			wantErr: true,
		},
		{
			name: "project metadata folder is a file",
			setup: func(t *testing.T, root string) {
				t.Helper()

				require.NoError(t, os.WriteFile(
					filepath.Join(root, projectMetadataFolder),
					[]byte("not a directory"),
					0600,
				))
			},
			wantErr: true,
		},
		{
			name: "project metadata file missing",
			setup: func(t *testing.T, root string) {
				t.Helper()

				require.NoError(t, os.Mkdir(
					filepath.Join(root, projectMetadataFolder),
					0750,
				))
			},
			wantErr: true,
		},
		{
			name: "invalid project metadata",
			setup: func(t *testing.T, root string) {
				t.Helper()

				require.NoError(t, os.Mkdir(
					filepath.Join(root, projectMetadataFolder),
					0750,
				))

				require.NoError(t, os.WriteFile(
					filepath.Join(root, projectMetadataFolder, projectMetadataFile),
					[]byte("{invalid json"),
					0600,
				))
			},
			wantErr: true,
		},
		{
			name: "scene folder missing",
			setup: func(t *testing.T, root string) {
				t.Helper()

				writeProjectMetadata(t, root, ProjectDetails{
					ID:            "test-id",
					Name:          "Test Project",
					SchemaVersion: 1,
					CreatedAt:     time.Now(),
				})
			},
			wantErr: true,
		},
		{
			name: "scene file missing",
			setup: func(t *testing.T, root string) {
				t.Helper()

				writeProjectMetadata(t, root, ProjectDetails{
					ID:            "test-id",
					Name:          "Test Project",
					SchemaVersion: 1,
					CreatedAt:     time.Now(),
				})

				require.NoError(t, os.Mkdir(
					filepath.Join(root, projectScenesFolder),
					0750,
				))
			},
			wantErr: true,
		},
		{
			name: "valid metadata but malformed scene JSON",
			setup: func(t *testing.T, root string) {
				t.Helper()

				writeProjectMetadata(t, root, ProjectDetails{
					ID:            "test-id",
					Name:          "Test Project",
					SchemaVersion: 1,
					CreatedAt:     time.Now(),
				})

				scenePath := filepath.Join(root, projectScenesFolder)
				require.NoError(t, os.Mkdir(scenePath, 0750))

				require.NoError(t, os.WriteFile(
					filepath.Join(scenePath, scene.GameFile),
					[]byte("{invalid json"),
					0600,
				))
			},
		},
		{
			name: "metadata file is a directory",
			setup: func(t *testing.T, root string) {
				t.Helper()

				require.NoError(t, os.Mkdir(
					filepath.Join(root, projectMetadataFolder),
					0750,
				))

				require.NoError(t, os.Mkdir(
					filepath.Join(root, projectMetadataFolder, projectMetadataFile),
					0750,
				))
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

// Local representation used only to inspect the persisted scene JSON.
type sceneJSONForTest struct {
	ID          string                         `json:"id"`
	Name        string                         `json:"name"`
	CreatedAt   time.Time                      `json:"createdAt"`
	UpdatedAt   time.Time                      `json:"updatedAt"`
	Gameobjects []gameobject.GameobjectDetails `json:"gameobjects"`
}
