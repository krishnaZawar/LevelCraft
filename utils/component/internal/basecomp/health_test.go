package basecomp

import (
	"encoding/json"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/stretchr/testify/assert"
)

func Test_MarshalAndUnmarshalHealh(t *testing.T) {
	health := 10
	expected := NewHealth(health)

	found := NewBaseHealth()

	details := expected.GetComponentDetails()
	err := found.BuildFromDetails(details.Data)
	assert.Nil(t, err)

	assert.Equal(t, base.ComponentName_Health, details.Name)
	assert.Equal(t, expected, found)
}

func Test_NewHealth(t *testing.T) {
	t.Run("health set to positive", func(t *testing.T) {
		h := 10
		health := NewHealth(h)

		assert.Equal(t, h, health.GetHealth())
	})
	t.Run("health set to negative", func(t *testing.T) {
		health := NewHealth(-10)

		assert.Equal(t, defaultHealth, health.GetHealth())
	})
}

func Test_AddHealth(t *testing.T) {
	t.Run("positive health added", func(t *testing.T) {
		initial := 100
		add := 10
		comp := NewHealth(initial)
		comp.Add(add)

		expected := initial + add
		assert.Equal(t, expected, comp.GetHealth())
	})
	t.Run("negative health added", func(t *testing.T) {
		initial := 100
		add := -10
		comp := NewHealth(initial)
		comp.Add(add)

		assert.Equal(t, initial, comp.GetHealth())
	})
}

func Test_SubtractHealth(t *testing.T) {
	t.Run("positive health subtracted", func(t *testing.T) {
		initial := 100
		add := 10
		comp := NewHealth(initial)
		comp.Subtract(add)

		expected := initial - add
		assert.Equal(t, expected, comp.GetHealth())
	})
	t.Run("negative health subtracted", func(t *testing.T) {
		initial := 100
		add := -10
		comp := NewHealth(initial)
		comp.Subtract(add)

		assert.Equal(t, initial, comp.GetHealth())
	})
}

func Test_HasNoHealth(t *testing.T) {
	t.Run("has health left", func(t *testing.T) {
		comp := NewHealth(10)
		assert.Equal(t, false, comp.HasNoHealth())
	})
	t.Run("zero health left", func(t *testing.T) {
		h := 10
		comp := NewHealth(h)
		comp.Subtract(h)
		assert.Equal(t, true, comp.HasNoHealth())
	})
	t.Run("negative health left", func(t *testing.T) {
		h := 10
		comp := NewHealth(h)
		comp.Subtract(2 * h)
		assert.Equal(t, true, comp.HasNoHealth())
	})
}

func Test_UnmarshalHealth(t *testing.T) {
	tests := []struct {
		name         string
		baseComp     *Health
		data         json.RawMessage
		expectedErr  bool
		expectedComp *Health
	}{
		{
			name:     "valid unmarshal",
			baseComp: NewBaseHealth(),
			data: json.RawMessage(`{
				"health": 10
			}`),
			expectedErr:  false,
			expectedComp: NewHealth(10),
		},
		{
			name:     "invalid unmarshal",
			baseComp: NewBaseHealth(),
			data: json.RawMessage(`{
				"health: 100
			}`),
			expectedErr:  true,
			expectedComp: NewBaseHealth(),
		},
		{
			name:     "health is 0",
			baseComp: NewBaseHealth(),
			data: json.RawMessage(`{
				"health": 0
			}`),
			expectedErr:  true,
			expectedComp: NewBaseHealth(),
		},
		{
			name:     "health is -ve",
			baseComp: NewBaseHealth(),
			data: json.RawMessage(`{
				"health": -10
			}`),
			expectedErr:  true,
			expectedComp: NewBaseHealth(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.baseComp.BuildFromDetails(tt.data)
			if tt.expectedErr {
				assert.NotNil(t, err)
			} else {
				assert.Nil(t, err)
			}
			assert.Equal(t, tt.expectedComp.health, tt.baseComp.health)
		})
	}
}
