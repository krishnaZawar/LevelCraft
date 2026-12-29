package scene

import (
	"testing"
	"time"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
	"github.com/krishnaZawar/LevelCraft/utils/input"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestComponentRegistry() *component.ComponentRegistry {
	return component.NewComponentRegistry(&input.InputMapping{})
}

func Test_GetGamesceneDetails(t *testing.T) {
	t.Run("empty scene", func(t *testing.T) {
		gs := &GameScene{
			Gameobjects: map[string]*gameobject.Gameobject{},
		}

		details := gs.getGamesceneDetails()

		assert.Empty(t, details.Gameobjects)
		assert.NotNil(t, details.Gameobjects)
	})

	t.Run("scene with gameobjects", func(t *testing.T) {
		registry := newTestComponentRegistry()

		obj1 := gameobject.NewGameobjectWithID("object-1", registry)
		obj1.SetName("Player")
		obj1.SetGroup("player")

		obj2 := gameobject.NewGameobjectWithID("object-2", registry)
		obj2.SetName("Enemy")
		obj2.SetGroup("enemy")

		gs := &GameScene{
			Gameobjects: map[string]*gameobject.Gameobject{
				obj1.GetID(): obj1,
				obj2.GetID(): obj2,
			},
		}

		details := gs.getGamesceneDetails()

		require.Len(t, details.Gameobjects, 2)

		objectsByID := make(map[string]gameobject.GameobjectDetails)
		for _, obj := range details.Gameobjects {
			objectsByID[obj.Id] = obj
		}

		assert.Equal(t, "Player", objectsByID["object-1"].Name)
		assert.Equal(t, "player", objectsByID["object-1"].Group)

		assert.Equal(t, "Enemy", objectsByID["object-2"].Name)
		assert.Equal(t, "enemy", objectsByID["object-2"].Group)
	})

	t.Run("preserves scene metadata", func(t *testing.T) {
		createdAt := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
		updatedAt := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

		gs := &GameScene{
			metadata: SceneMetadata{
				ID:        "scene-1",
				Name:      "MainScene",
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
			Gameobjects: map[string]*gameobject.Gameobject{},
		}

		details := gs.getGamesceneDetails()

		assert.Equal(t, "scene-1", details.ID)
		assert.Equal(t, "MainScene", details.Name)
		assert.Equal(t, createdAt, details.CreatedAt)
		assert.Equal(t, updatedAt, details.UpdatedAt)
	})
}

func Test_BuildGamescene(t *testing.T) {
	registry := newTestComponentRegistry()

	t.Run("empty scene", func(t *testing.T) {
		details := gamesceneJSON{}

		gs, err := details.buildGamescene(registry)

		require.NoError(t, err)
		require.NotNil(t, gs)
		assert.Empty(t, gs.Gameobjects)
	})

	t.Run("valid gameobjects", func(t *testing.T) {
		details := gamesceneJSON{
			Gameobjects: []gameobject.GameobjectDetails{
				{
					Id:    "object-1",
					Name:  "Player",
					Group: "player",
				},
				{
					Id:    "object-2",
					Name:  "Enemy",
					Group: "enemy",
				},
			},
		}

		gs, err := details.buildGamescene(registry)

		require.NoError(t, err)
		require.NotNil(t, gs)
		require.Len(t, gs.Gameobjects, 2)

		player, found := gs.Gameobjects["object-1"]
		require.True(t, found)
		assert.Equal(t, "object-1", player.GetID())
		assert.Equal(t, "Player", player.GetName())
		assert.Equal(t, "player", player.GetGroup())

		enemy, found := gs.Gameobjects["object-2"]
		require.True(t, found)
		assert.Equal(t, "object-2", enemy.GetID())
		assert.Equal(t, "Enemy", enemy.GetName())
		assert.Equal(t, "enemy", enemy.GetGroup())
	})

	t.Run("preserves scene metadata", func(t *testing.T) {
		createdAt := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
		updatedAt := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

		details := gamesceneJSON{
			SceneMetadata: SceneMetadata{
				ID:        "scene-1",
				Name:      "MainScene",
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		}

		gs, err := details.buildGamescene(registry)

		require.NoError(t, err)
		require.NotNil(t, gs)

		assert.Equal(t, details.SceneMetadata, gs.metadata)
	})

	t.Run("duplicate object IDs", func(t *testing.T) {
		details := gamesceneJSON{
			Gameobjects: []gameobject.GameobjectDetails{
				{
					Id:   "object-1",
					Name: "Player",
				},
				{
					Id:   "object-1",
					Name: "Enemy",
				},
			},
		}

		gs, err := details.buildGamescene(registry)

		require.Error(t, err)
		assert.Nil(t, gs)
		assert.ErrorContains(t, err, "duplicate objectIDs")
	})

	t.Run("unknown component", func(t *testing.T) {
		details := gamesceneJSON{
			Gameobjects: []gameobject.GameobjectDetails{
				{
					Id:   "object-1",
					Name: "Player",
					Components: []component.ComponentDetails{
						{
							Name: "UnknownComponent",
						},
					},
				},
			},
		}

		gs, err := details.buildGamescene(registry)

		require.Error(t, err)
		assert.Nil(t, gs)
		assert.ErrorContains(t, err, "UnknownComponent")
	})

	t.Run("invalid component details", func(t *testing.T) {
		details := gamesceneJSON{
			Gameobjects: []gameobject.GameobjectDetails{
				{
					Id:   "object-1",
					Name: "Player",
					Components: []component.ComponentDetails{
						{
							Name: "Transform",
							Data: nil,
						},
					},
				},
			},
		}

		gs, err := details.buildGamescene(registry)

		require.Error(t, err)
		assert.Nil(t, gs)
	})
}

func Test_GameSceneConversionRoundTrip(t *testing.T) {
	registry := newTestComponentRegistry()

	createdAt := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

	original := &GameScene{
		metadata: SceneMetadata{
			ID:        "scene-1",
			Name:      "MainScene",
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
		},
		Gameobjects: make(map[string]*gameobject.Gameobject),
	}

	obj := gameobject.NewGameobjectWithID("object-1", registry)
	obj.SetName("Player")
	obj.SetGroup("player")

	require.NoError(t, obj.AddComponent(
		component.NewTransform(100, 200, 50, 50),
	))

	original.Gameobjects[obj.GetID()] = obj

	details := original.getGamesceneDetails()

	rebuilt, err := details.buildGamescene(registry)

	require.NoError(t, err)
	require.NotNil(t, rebuilt)

	assert.Equal(t, original.metadata, rebuilt.metadata)

	require.Contains(t, rebuilt.Gameobjects, "object-1")

	rebuiltObj := rebuilt.Gameobjects["object-1"]

	assert.Equal(t, obj.GetID(), rebuiltObj.GetID())
	assert.Equal(t, obj.GetName(), rebuiltObj.GetName())
	assert.Equal(t, obj.GetGroup(), rebuiltObj.GetGroup())

	originalDetails := obj.GetGameobjectDetails()
	rebuiltDetails := rebuiltObj.GetGameobjectDetails()

	assert.Equal(t, originalDetails, rebuiltDetails)
}
