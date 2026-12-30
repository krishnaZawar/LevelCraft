package scene

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
	"github.com/krishnaZawar/LevelCraft/utils/input"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestSceneManager(t *testing.T) (*FileBasedSceneManager, string) {
	t.Helper()

	dir := t.TempDir()
	registry := component.NewComponentRegistry(&input.InputMapping{})

	return NewFileBasedSceneManager(dir, registry), dir
}

func writeTestScene(t *testing.T, dir string, data string) {
	t.Helper()

	err := os.WriteFile(
		filepath.Join(dir, GameFile),
		[]byte(data),
		0600,
	)
	require.NoError(t, err)
}

func Test_FileBasedSceneManager_Create(t *testing.T) {
	t.Run("creates empty scene", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		before := time.Now()
		scene, err := manager.Create()
		after := time.Now()

		require.NoError(t, err)
		require.NotNil(t, scene)
		assert.Empty(t, scene.Gameobjects)

		assert.NotEmpty(t, scene.metadata.ID)
		assert.Equal(t, "game-scene", scene.metadata.Name)
		assert.False(t, scene.metadata.CreatedAt.IsZero())
		assert.False(t, scene.metadata.UpdatedAt.IsZero())
		assert.Equal(t, scene.metadata.CreatedAt, scene.metadata.UpdatedAt)

		assert.False(t, scene.metadata.CreatedAt.Before(before))
		assert.False(t, scene.metadata.CreatedAt.After(after))

		data, err := os.ReadFile(filepath.Join(dir, GameFile)) // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
		require.NoError(t, err)

		var savedDetails gamesceneJSON
		require.NoError(t, json.Unmarshal(data, &savedDetails))

		assert.Equal(t, scene.metadata.ID, savedDetails.ID)
		assert.Equal(t, scene.metadata.Name, savedDetails.Name)
		assert.True(t, scene.metadata.CreatedAt.Equal(savedDetails.CreatedAt))
		assert.True(t, scene.metadata.UpdatedAt.Equal(savedDetails.UpdatedAt))
		assert.Empty(t, savedDetails.Gameobjects)
	})

	t.Run("returns error when scene folder does not exist", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "non-existent")
		registry := component.NewComponentRegistry(&input.InputMapping{})
		manager := NewFileBasedSceneManager(dir, registry)

		scene, err := manager.Create()

		require.Error(t, err)
		assert.Nil(t, scene)
	})
}

func Test_FileBasedSceneManager_Load(t *testing.T) {
	t.Run("loads existing scene", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		sceneData := `{
			"id": "scene-1",
			"name": "MainScene",
			"createdAt": "2026-01-01T10:00:00Z",
			"updatedAt": "2026-01-02T10:00:00Z",
			"gameobjects": [
				{
					"id": "object-1",
					"name": "Player",
					"group": "player",
					"components": []
				},
				{
					"id": "object-2",
					"name": "Enemy",
					"group": "enemy",
					"components": []
				}
			]
		}`

		writeTestScene(t, dir, sceneData)

		scene, err := manager.Load()

		require.NoError(t, err)
		require.NotNil(t, scene)
		require.Len(t, scene.Gameobjects, 2)

		assert.Equal(t, "scene-1", scene.metadata.ID)
		assert.Equal(t, "MainScene", scene.metadata.Name)
		assert.Equal(t, time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC), scene.metadata.CreatedAt)
		assert.Equal(t, time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC), scene.metadata.UpdatedAt)

		player, found := scene.Gameobjects["object-1"]
		require.True(t, found)
		assert.Equal(t, "Player", player.GetName())
		assert.Equal(t, "player", player.GetGroup())

		enemy, found := scene.Gameobjects["object-2"]
		require.True(t, found)
		assert.Equal(t, "Enemy", enemy.GetName())
		assert.Equal(t, "enemy", enemy.GetGroup())
	})

	t.Run("loads empty scene", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		writeTestScene(t, dir, `{
			"id": "scene-1",
			"name": "MainScene",
			"gameobjects": []
		}`)

		scene, err := manager.Load()

		require.NoError(t, err)
		require.NotNil(t, scene)
		assert.Empty(t, scene.Gameobjects)
		assert.Equal(t, "scene-1", scene.metadata.ID)
		assert.Equal(t, "MainScene", scene.metadata.Name)
	})

	t.Run("returns error when scene file does not exist", func(t *testing.T) {
		manager, _ := newTestSceneManager(t)

		scene, err := manager.Load()

		require.Error(t, err)
		assert.Nil(t, scene)
	})

	t.Run("returns error for malformed JSON", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		writeTestScene(t, dir, `{invalid json}`)

		scene, err := manager.Load()

		require.Error(t, err)
		assert.Nil(t, scene)
	})

	t.Run("returns error for duplicate object IDs", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		sceneData := `{
			"id": "scene-1",
			"name": "MainScene",
			"gameobjects": [
				{"id": "object-1", "name": "Player", "group": "player", "components": []},
				{"id": "object-1", "name": "Enemy", "group": "enemy", "components": []}
			]
		}`

		writeTestScene(t, dir, sceneData)

		scene, err := manager.Load()

		require.Error(t, err)
		assert.Nil(t, scene)
		assert.ErrorContains(t, err, "duplicate objectIDs")
	})

	t.Run("returns error for unknown component", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		sceneData := `{
			"id": "scene-1",
			"name": "MainScene",
			"gameobjects": [
				{
					"id": "object-1",
					"name": "Player",
					"components": [
						{"name": "UnknownComponent", "data": {}}
					]
				}
			]
		}`

		writeTestScene(t, dir, sceneData)

		scene, err := manager.Load()

		require.Error(t, err)
		assert.Nil(t, scene)
		assert.ErrorContains(t, err, "UnknownComponent")
	})

	t.Run("returns error for invalid component details", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		sceneData := `{
			"id": "scene-1",
			"name": "MainScene",
			"gameobjects": [
				{
					"id": "object-1",
					"name": "Player",
					"components": [
						{"name": "Transform", "data": null}
					]
				}
			]
		}`

		writeTestScene(t, dir, sceneData)

		scene, err := manager.Load()

		require.Error(t, err)
		assert.Nil(t, scene)
	})
}

func Test_FileBasedSceneManager_Save(t *testing.T) {
	t.Run("saves empty scene", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		scene := &GameScene{
			metadata: SceneMetadata{
				ID:        "scene-1",
				Name:      "MainScene",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			Gameobjects: map[string]*gameobject.Gameobject{},
		}

		err := manager.Save(scene)

		require.NoError(t, err)

		data, err := os.ReadFile(filepath.Join(dir, GameFile)) // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
		require.NoError(t, err)

		var savedDetails gamesceneJSON
		require.NoError(t, json.Unmarshal(data, &savedDetails))

		assert.Equal(t, scene.metadata.ID, savedDetails.ID)
		assert.Equal(t, scene.metadata.Name, savedDetails.Name)
		assert.True(t, scene.metadata.CreatedAt.Equal(savedDetails.CreatedAt))
		assert.True(t, scene.metadata.UpdatedAt.Equal(savedDetails.UpdatedAt))
		assert.Empty(t, savedDetails.Gameobjects)
	})

	t.Run("saves scene with gameobjects", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		obj := gameobject.NewGameobjectWithID("object-1", manager.compRegistry)
		obj.SetName("Player")
		obj.SetGroup("player")

		require.NoError(t, obj.AddComponent(
			component.NewTransform(100, 200, 50, 50),
		))

		scene := &GameScene{
			metadata: SceneMetadata{
				ID:        "scene-1",
				Name:      "MainScene",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			Gameobjects: map[string]*gameobject.Gameobject{
				obj.GetID(): obj,
			},
		}

		err := manager.Save(scene)
		require.NoError(t, err)

		data, err := os.ReadFile(filepath.Join(dir, GameFile)) // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
		require.NoError(t, err)

		var savedDetails gamesceneJSON
		err = json.Unmarshal(data, &savedDetails)
		require.NoError(t, err)

		require.Len(t, savedDetails.Gameobjects, 1)

		assert.Equal(t, "scene-1", savedDetails.ID)
		assert.Equal(t, "MainScene", savedDetails.Name)

		savedObj := savedDetails.Gameobjects[0]

		assert.Equal(t, "object-1", savedObj.Id)
		assert.Equal(t, "Player", savedObj.Name)
		assert.Equal(t, "player", savedObj.Group)
		require.Len(t, savedObj.Components, 1)
		assert.Equal(t, "Transform", savedObj.Components[0].Name)
	})

	t.Run("updates UpdatedAt when saving", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		scene := &GameScene{
			metadata: SceneMetadata{
				ID:        "scene-1",
				Name:      "MainScene",
				CreatedAt: time.Now().Add(-24 * time.Hour),
				UpdatedAt: time.Now().Add(-1 * time.Hour),
			},
			Gameobjects: map[string]*gameobject.Gameobject{},
		}

		err := manager.Save(scene)
		require.NoError(t, err)

		data, err := os.ReadFile(filepath.Join(dir, GameFile)) // #nosec G304 -- Filename is an internal constant; the path is constructed from validated project data.
		require.NoError(t, err)

		var savedDetails gamesceneJSON
		require.NoError(t, json.Unmarshal(data, &savedDetails))

		assert.Equal(t, scene.metadata.ID, savedDetails.ID)
		assert.Equal(t, scene.metadata.Name, savedDetails.Name)
		assert.True(t, scene.metadata.CreatedAt.Equal(savedDetails.CreatedAt))
		assert.True(t, scene.metadata.UpdatedAt.Equal(savedDetails.UpdatedAt))
	})

	t.Run("saved scene can be loaded back", func(t *testing.T) {
		manager, _ := newTestSceneManager(t)

		obj := gameobject.NewGameobjectWithID("object-1", manager.compRegistry)
		obj.SetName("Player")
		obj.SetGroup("player")

		require.NoError(t, obj.AddComponent(
			component.NewTransform(100, 200, 50, 50),
		))

		original := &GameScene{
			metadata: SceneMetadata{
				ID:        "scene-1",
				Name:      "MainScene",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			Gameobjects: map[string]*gameobject.Gameobject{
				obj.GetID(): obj,
			},
		}

		err := manager.Save(original)
		require.NoError(t, err)

		loaded, err := manager.Load()
		require.NoError(t, err)

		assert.Equal(t, original.metadata.ID, loaded.metadata.ID)
		assert.Equal(t, original.metadata.Name, loaded.metadata.Name)
		assert.True(t, original.metadata.CreatedAt.Equal(loaded.metadata.CreatedAt))

		require.Contains(t, loaded.Gameobjects, "object-1")

		assert.Equal(
			t,
			obj.GetGameobjectDetails(),
			loaded.Gameobjects["object-1"].GetGameobjectDetails(),
		)
	})

	t.Run("returns error when scene folder does not exist", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "non-existent")
		registry := component.NewComponentRegistry(&input.InputMapping{})
		manager := NewFileBasedSceneManager(dir, registry)

		scene := &GameScene{
			Gameobjects: map[string]*gameobject.Gameobject{},
		}

		err := manager.Save(scene)

		require.Error(t, err)
	})
}

func Test_FileBasedSceneManager_Validate(t *testing.T) {
	t.Run("valid scene file exists", func(t *testing.T) {
		manager, dir := newTestSceneManager(t)

		writeTestScene(t, dir, `{
			"id": "scene-1",
			"name": "MainScene",
			"gameobjects": []
		}`)

		err := manager.Validate()

		assert.NoError(t, err)
	})

	t.Run("scene file does not exist", func(t *testing.T) {
		manager, _ := newTestSceneManager(t)

		err := manager.Validate()

		require.Error(t, err)
	})

	t.Run("scene folder does not exist", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "non-existent")
		registry := component.NewComponentRegistry(&input.InputMapping{})
		manager := NewFileBasedSceneManager(dir, registry)

		err := manager.Validate()

		require.Error(t, err)
	})
}
