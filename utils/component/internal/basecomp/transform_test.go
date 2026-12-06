package basecomp

import (
	"encoding/json"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/stretchr/testify/assert"
)

func Test_GetTransform(t *testing.T) {
	x, y, w, h := 100.0, 100.0, 100.0, 100.0
	tr := NewTransform(x, y, w, h)

	actualX, actualY := tr.GetPosition()
	actualW, actualH := tr.GetDimension()

	assert.Equal(t, x, actualX)
	assert.Equal(t, y, actualY)

	assert.Equal(t, w, actualW)
	assert.Equal(t, h, actualH)
}

func Test_UpdateTransform(t *testing.T) {
	tr := NewTransform(50, 50, 50, 50)

	x, y, w, h := 100.0, 100.0, 100.0, 100.0

	tr.UpdatePosition(x, y)
	tr.UpdateDimension(w, h)

	actualX, actualY := tr.GetPosition()
	actualW, actualH := tr.GetDimension()

	assert.Equal(t, x, actualX)
	assert.Equal(t, y, actualY)

	assert.Equal(t, w, actualW)
	assert.Equal(t, h, actualH)
}

func Test_UpdateDimension(t *testing.T) {
	t.Run("both are positive", func(t *testing.T) {
		tr := NewTransform(20, 20, 20, 20)
		w, h := 10.0, 10.0
		tr.UpdateDimension(w, h)
		foundW, foundH := tr.GetDimension()
		assert.Equal(t, w, foundW)
		assert.Equal(t, h, foundH)
	})
	t.Run("w is -ve", func(t *testing.T) {
		tr := NewTransform(20, 20, 20, 20)
		w, h := -10.0, 10.0
		tr.UpdateDimension(w, h)
		foundW, foundH := tr.GetDimension()
		assert.Equal(t, minDimensionValue, foundW)
		assert.Equal(t, h, foundH)
	})
	t.Run("h is -ve", func(t *testing.T) {
		tr := NewTransform(20, 20, 20, 20)
		w, h := 10.0, -10.0
		tr.UpdateDimension(w, h)
		foundW, foundH := tr.GetDimension()
		assert.Equal(t, w, foundW)
		assert.Equal(t, minDimensionValue, foundH)
	})
}

func Test_MarshalAndUnmarshalTransform(t *testing.T) {
	x, y, w, h := 100.0, 120.0, 140.0, 160.0
	expected := NewTransform(x, y, w, h)

	found := NewBaseTransform()

	details := expected.GetComponentDetails()
	err := found.BuildFromDetails(details.Data)
	assert.Nil(t, err)

	assert.Equal(t, base.ComponentName_Transform, details.Name)
	assert.Equal(t, expected, found)
}

func Test_UnmarshalTransform(t *testing.T) {
	tests := []struct {
		name         string
		baseComp     *Transform
		data         json.RawMessage
		expectedErr  bool
		expectedComp *Transform
	}{
		{
			name:     "valid unmarshal",
			baseComp: NewBaseTransform(),
			data: json.RawMessage(
				`{
					"x": 100,
					"y": 120,
					"w": 140,
					"h": 160
				}`,
			),
			expectedErr:  false,
			expectedComp: NewTransform(100, 120, 140, 160),
		},
		{
			name:     "invalid unmarshal",
			baseComp: NewBaseTransform(),
			data: json.RawMessage(
				`{
					"x": 100,
					"y": 120,
					"w": 140
					"h": 160
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseTransform(),
		},
		{
			name:     "w is zero",
			baseComp: NewBaseTransform(),
			data: json.RawMessage(
				`{
					"x": 100,
					"y": 120,
					"w": 0,
					"h": 160
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseTransform(),
		},
		{
			name:     "w is -ve",
			baseComp: NewBaseTransform(),
			data: json.RawMessage(
				`{
					"x": 100,
					"y": 120,
					"w": -10,
					"h": 160
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseTransform(),
		},
		{
			name:     "h is zero",
			baseComp: NewBaseTransform(),
			data: json.RawMessage(
				`{
					"x": 100,
					"y": 120,
					"w": 140,
					"h": 0
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseTransform(),
		},
		{
			name:     "h is -ve",
			baseComp: NewBaseTransform(),
			data: json.RawMessage(
				`{
					"x": 100,
					"y": 120,
					"w": 10,
					"h": -10
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseTransform(),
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
			assert.Equal(t, tt.expectedComp.x, tt.baseComp.x)
			assert.Equal(t, tt.expectedComp.y, tt.baseComp.y)
			assert.Equal(t, tt.expectedComp.w, tt.baseComp.w)
			assert.Equal(t, tt.expectedComp.h, tt.baseComp.h)
		})
	}
}
