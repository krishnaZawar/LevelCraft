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
