package scene

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/component"
	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
	"github.com/krishnaZawar/LevelCraft/utils/input"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var test_compRegistry = component.NewComponentRegistry(&input.InputMapping{})

func TestBuildGamesceneFromDetails(t *testing.T) {
	tests := []struct {
		name        string
		data        []byte
		wantErr     bool
		wantObjects int
	}{
		{
			name:        "valid scene with multiple gameobjects",
			data:        []byte(`[{"id":"obj1"},{"id":"obj2"}]`),
			wantObjects: 2,
		},
		{
			name:        "empty scene",
			data:        []byte(`[]`),
			wantObjects: 0,
		},
		{
			name:    "invalid JSON",
			data:    []byte(`invalid json`),
			wantErr: true,
		},
		{
			name:    "duplicate gameobject IDs",
			data:    []byte(`[{"id":"obj1"},{"id":"obj1"}]`),
			wantErr: true,
		},
		{
			name:    "invalid gameobject details",
			data:    []byte(`[{"id":"obj1","components":[{"type":"invalid"}]}]`),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scene, err := BuildGamesceneFromDetails(
				tt.data,
				test_compRegistry,
			)

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			if scene == nil {
				t.Fatal("expected a gamescene, got nil")
			}

			if len(scene.Gameobjects) != tt.wantObjects {
				t.Errorf(
					"expected %d gameobjects, got %d",
					tt.wantObjects,
					len(scene.Gameobjects),
				)
			}
		})
	}
}

func TestBuildDetailsFromGamescene(t *testing.T) {
	t.Run("nil gamescene passed", func(t *testing.T) {
		data, err := BuildDetailsFromGamescene(nil)
		require.Error(t, err)
		assert.Nil(t, data)
	})

	t.Run("non nil gamescene passed", func(t *testing.T) {
		tests := []struct {
			name        string
			scene       *GameScene
			wantObjects int
			wantErr     bool
		}{
			{
				name: "scene with multiple gameobjects",
				scene: &GameScene{
					Gameobjects: map[string]*gameobject.Gameobject{
						"obj1": gameobject.NewGameobjectWithID("obj1", test_compRegistry),
						"obj2": gameobject.NewGameobjectWithID("obj2", test_compRegistry),
					},
				},
				wantObjects: 2,
			},
			{
				name: "empty scene",
				scene: &GameScene{
					Gameobjects: map[string]*gameobject.Gameobject{},
				},
				wantObjects: 0,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				data, err := BuildDetailsFromGamescene(tt.scene)

				if tt.wantErr {
					require.Error(t, err)
				}
				require.NoError(t, err)

				var details []gameobject.GameobjectDetails
				if err := json.Unmarshal(data, &details); err != nil {
					t.Fatalf("failed to unmarshal generated JSON: %v", err)
				}

				if len(details) != tt.wantObjects {
					t.Errorf(
						"expected %d gameobjects, got %d",
						tt.wantObjects,
						len(details),
					)
				}

				// Verify that all gameobject IDs are preserved.
				ids := make(map[string]bool)
				for _, detail := range details {
					ids[detail.Id] = true
				}

				for id := range tt.scene.Gameobjects {
					if !ids[id] {
						t.Errorf("gameobject ID %q was not preserved", id)
					}
				}
			})
		}
	})
}

func TestBuildGamesceneDetailsRoundTrip(t *testing.T) {
	originalData := []byte(`[
		{"id":"obj1"},
		{"id":"obj2"}
	]`)

	scene, err := BuildGamesceneFromDetails(originalData, test_compRegistry)
	if err != nil {
		t.Fatalf("failed to build gamescene: %v", err)
	}

	data, err := BuildDetailsFromGamescene(scene)
	if err != nil {
		t.Fatalf("failed to build gamescene details: %v", err)
	}

	rebuiltScene, err := BuildGamesceneFromDetails(data, test_compRegistry)
	if err != nil {
		t.Fatalf("failed to rebuild gamescene: %v", err)
	}

	if len(rebuiltScene.Gameobjects) != len(scene.Gameobjects) {
		t.Fatalf(
			"expected %d gameobjects after round trip, got %d",
			len(scene.Gameobjects),
			len(rebuiltScene.Gameobjects),
		)
	}

	for id := range scene.Gameobjects {
		if _, exists := rebuiltScene.Gameobjects[id]; !exists {
			t.Errorf("gameobject %q missing after round trip", id)
		}
	}
}

func TestBuildGamesceneFromDetailsDuplicateError(t *testing.T) {
	data := []byte(`[
		{"id":"duplicate"},
		{"id":"duplicate"}
	]`)

	_, err := BuildGamesceneFromDetails(data, test_compRegistry)
	if err == nil {
		t.Fatal("expected duplicate ID error, got nil")
	}

	if !strings.Contains(err.Error(), "duplicate objectIDs") {
		t.Errorf("unexpected error message: %v", err)
	}
}

// Saving a scene nobody changed should produce the same bytes. Before the
// scene carried an order that was not true: both the objects and each
// object's components came out of a map, so every save rewrote the file.
func TestSceneOrderIsStable(t *testing.T) {
	scenaData := []byte(`[
		{"id":"obj1","name":"Player","group":"player","components":[
			{"name":"Transform","data":{"x":1,"y":2,"w":3,"h":4}},
			{"name":"Color","data":{"r":1,"g":2,"b":3,"a":4}},
			{"name":"Collider","data":{"immovable":false}}]},
		{"id":"obj2","name":"Wall","group":"walls","components":[
			{"name":"Collider","data":{"immovable":true}},
			{"name":"Transform","data":{"x":5,"y":6,"w":7,"h":8}}]},
		{"id":"obj3","name":"Coin","group":"coins","components":[]}
	]`)

	t.Run("a round trip preserves object and component order", func(t *testing.T) {
		scene, err := BuildGamesceneFromDetails(scenaData, test_compRegistry)
		require.NoError(t, err)

		var ids []string
		for _, obj := range scene.ObjectsInOrder() {
			ids = append(ids, obj.GetID())
		}
		assert.Equal(t, []string{"obj1", "obj2", "obj3"}, ids)

		var first []string
		for _, details := range scene.Gameobjects["obj2"].GetGameobjectDetails().Components {
			first = append(first, details.Name)
		}
		assert.Equal(t, []string{"Collider", "Transform"}, first)
	})

	t.Run("saving an unchanged scene is byte for byte identical", func(t *testing.T) {
		scene, err := BuildGamesceneFromDetails(scenaData, test_compRegistry)
		require.NoError(t, err)

		want, err := BuildDetailsFromGamescene(scene)
		require.NoError(t, err)
		for range 20 {
			got, err := BuildDetailsFromGamescene(scene)
			require.NoError(t, err)
			assert.Equal(t, string(want), string(got))
		}
	})

	t.Run("reloading what was saved gives the same file again", func(t *testing.T) {
		scene, err := BuildGamesceneFromDetails(scenaData, test_compRegistry)
		require.NoError(t, err)
		saved, err := BuildDetailsFromGamescene(scene)
		require.NoError(t, err)

		reloaded, err := BuildGamesceneFromDetails(saved, test_compRegistry)
		require.NoError(t, err)
		resaved, err := BuildDetailsFromGamescene(reloaded)
		require.NoError(t, err)

		assert.Equal(t, string(saved), string(resaved))
	})

	t.Run("a scene assembled without an order still reads back the same", func(t *testing.T) {
		scene := &GameScene{Gameobjects: map[string]*gameobject.Gameobject{}}
		for _, id := range []string{"c", "a", "b"} {
			scene.Gameobjects[id] = gameobject.NewGameobjectWithID(id, test_compRegistry)
		}
		var want []string
		for _, obj := range scene.ObjectsInOrder() {
			want = append(want, obj.GetID())
		}
		assert.Equal(t, []string{"a", "b", "c"}, want, "falls back to id order rather than map order")
		for range 20 {
			var got []string
			for _, obj := range scene.ObjectsInOrder() {
				got = append(got, obj.GetID())
			}
			assert.Equal(t, want, got)
		}
	})

	t.Run("add and remove keep the order honest", func(t *testing.T) {
		scene, err := BuildGamesceneFromDetails(scenaData, test_compRegistry)
		require.NoError(t, err)

		added := gameobject.NewGameobjectWithID("obj4", test_compRegistry)
		scene.AddGameobject(added)
		scene.RemoveGameobject("obj2")
		scene.RemoveGameobject("missing")

		var ids []string
		for _, obj := range scene.ObjectsInOrder() {
			ids = append(ids, obj.GetID())
		}
		assert.Equal(t, []string{"obj1", "obj3", "obj4"}, ids)
		assert.Len(t, scene.Gameobjects, 3)
	})
}
