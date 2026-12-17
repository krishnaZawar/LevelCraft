package gamestatemanager

import (
	"encoding/json"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
	"github.com/krishnaZawar/LevelCraft/utils/input"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newGamestateManagerWithScene() *GameStateManager {
	return &GameStateManager{
		gamescene: &projectmanager.GameScene{
			Gameobjects: map[string]*gameobject.Gameobject{},
		},
	}
}

var registry = component.NewComponentRegistry(&input.InputMapping{})

func Test_AddGameobject(t *testing.T) {
	t.Run("add when gamescene is set", func(t *testing.T) {
		gsm := newGamestateManagerWithScene()
		err := gsm.AddGameobject(gameobject.NewGameobject(component.NewComponentRegistry(&input.InputMapping{})))
		require.NoError(t, err)

		objs, err := gsm.GetGameState()
		require.NoError(t, err)
		assert.Equal(t, 1, len(objs))
	})

	t.Run("when gamescene is not set", func(t *testing.T) {
		gsm := NewGameStateManager()
		err := gsm.AddGameobject(gameobject.NewGameobject(component.NewComponentRegistry(&input.InputMapping{})))
		require.Error(t, err)
	})
}

func Test_DeleteGameobject(t *testing.T) {
	t.Run("when gamescene is set", func(t *testing.T) {
		gsm := newGamestateManagerWithScene()
		obj := gameobject.NewGameobject(component.NewComponentRegistry(&input.InputMapping{}))

		err := gsm.AddGameobject(obj)
		require.NoError(t, err)

		t.Run("delete non existing gameobject", func(t *testing.T) {
			err := gsm.DeleteGameobject("")
			require.NoError(t, err)

			objs, err := gsm.GetGameState()
			require.NoError(t, err)
			assert.Equal(t, 1, len(objs))
		})
		t.Run("delete existing gameobject", func(t *testing.T) {
			err := gsm.DeleteGameobject(obj.GetID())
			require.NoError(t, err)

			objs, err := gsm.GetGameState()
			require.NoError(t, err)
			assert.Equal(t, 0, len(objs))
		})
	})
	t.Run("when gamescene is not set", func(t *testing.T) {
		gsm := NewGameStateManager()
		err := gsm.DeleteGameobject("id")
		require.Error(t, err)
	})
}

func Test_GetGameobject(t *testing.T) {
	t.Run("when gamescene is set", func(t *testing.T) {
		gsm := newGamestateManagerWithScene()
		expectedObj := gameobject.NewGameobject(component.NewComponentRegistry(&input.InputMapping{}))

		err := gsm.AddGameobject(expectedObj)
		require.NoError(t, err)

		found, obj, err := gsm.GetGameobject(expectedObj.GetID())
		require.NoError(t, err)
		assert.Equal(t, expectedObj, obj)
		assert.Equal(t, true, found)
	})
	t.Run("when gamescene is not set", func(t *testing.T) {
		gsm := NewGameStateManager()
		found, obj, err := gsm.GetGameobject("id")
		require.Error(t, err)
		assert.Equal(t, false, found)
		assert.Nil(t, obj)
	})
}

func Test_ListGameobjects(t *testing.T) {
	t.Run("without gamescene", func(t *testing.T) {
		gsm := NewGameStateManager()

		_, err := gsm.ListGameobjects()
		require.Error(t, err)
	})
	t.Run("with gamescene", func(t *testing.T) {
		gsm := newGamestateManagerWithScene()
		obj1 := gameobject.NewGameobject(registry)
		obj2 := gameobject.NewGameobject(registry)

		_ = gsm.AddGameobject(obj1)
		_ = gsm.AddGameobject(obj2)

		gameobjects, err := gsm.ListGameobjects()
		require.NoError(t, err)

		assert.Equal(t, 2, len(gameobjects))

		assert.Contains(t, gameobjects, obj1)
		assert.Contains(t, gameobjects, obj2)
	})

}

func Test_GetGameState(t *testing.T) {
	t.Run("with gamescene", func(t *testing.T) {
		defVal := 100.0
		gsm := newGamestateManagerWithScene()
		obj := gameobject.NewGameobject(component.NewComponentRegistry(&input.InputMapping{}))
		err := obj.AddComponent(component.NewTransform(defVal, defVal, defVal, defVal))
		require.NoError(t, err)

		err = gsm.AddGameobject(obj)
		require.NoError(t, err)

		expectState := []gameobject.GameobjectDetails{
			{
				Id:    obj.GetID(),
				Name:  obj.GetName(),
				Group: obj.GetGroup(),
				Components: []component.ComponentDetails{
					{
						Name: base.ComponentName_Transform,
						Data: json.RawMessage(`{
						"x": 100,
						"y": 100,
						"w": 100,
						"h": 100
					}`),
					},
				},
			},
		}

		state, err := gsm.GetGameState()
		require.NoError(t, err)

		assert.Equal(t, expectState[0].Id, state[0].Id)
		assert.Equal(t, expectState[0].Name, state[0].Name)
		assert.Equal(t, expectState[0].Group, state[0].Group)
		assert.Equal(t, expectState[0].Components[0].Name, state[0].Components[0].Name)
		assert.JSONEq(t, string(expectState[0].Components[0].Data), string(state[0].Components[0].Data))
	})
	t.Run("when gamescene is not set", func(t *testing.T) {
		gsm := NewGameStateManager()
		state, err := gsm.GetGameState()
		require.Error(t, err)
		assert.Nil(t, state)
	})
}

func Test_LoadScene(t *testing.T) {
	t.Run("non nil gamescene passed", func(t *testing.T) {
		gsm := NewGameStateManager()

		assert.Nil(t, gsm.gamescene)
		err := gsm.LoadScene(&projectmanager.GameScene{})
		require.NoError(t, err)
		assert.NotNil(t, gsm.gamescene)
	})
}
