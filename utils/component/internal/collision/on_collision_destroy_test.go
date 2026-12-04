package collision

import (
	"encoding/json"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/stretchr/testify/assert"
)

func Test_MarshalAndUnmarshalOnCollisionDestroy(t *testing.T) {
	expected := &OnCollisionDestroy{
		groups: []string{
			"group-a", "group-b",
		},
	}

	found := NewBaseOnCollisionDestroy()

	details := expected.GetComponentDetails()
	err := found.BuildFromDetails(details.Data)
	assert.Nil(t, err)

	assert.Equal(t, base.ComponentName_OnCollisionDestroy, details.Name)
	assert.Equal(t, expected, found)
}

func Test_GetGroups(t *testing.T) {
	expected := []string{
		"group-a", "group-b",
	}
	comp := &OnCollisionDestroy{
		groups: expected,
	}

	found := comp.GetGroups()

	assert.Equal(t, expected, found)
}

func Test_UnmarshalOnCollisionDestroy(t *testing.T) {
	tests := []struct {
		name         string
		baseComp     *OnCollisionDestroy
		data         json.RawMessage
		expectedErr  bool
		expectedComp *OnCollisionDestroy
	}{
		{
			name:     "valid unmarshal with groups added",
			baseComp: NewBaseOnCollisionDestroy(),
			data: json.RawMessage(
				`{
					"groups": ["group-a", "group-b"]
				}`,
			),
			expectedErr: false,
			expectedComp: &OnCollisionDestroy{
				groups: []string{
					"group-a", "group-b",
				},
			},
		},
		{
			name:     "valid unmarshal with empty groups list",
			baseComp: NewBaseOnCollisionDestroy(),
			data: json.RawMessage(
				`{
					"groups": []
				}`,
			),
			expectedErr: false,
			expectedComp: &OnCollisionDestroy{
				groups: []string{},
			},
		},
		{
			name:     "valid unmarshal with no groups list passed",
			baseComp: NewBaseOnCollisionDestroy(),
			data: json.RawMessage(
				`{}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseOnCollisionDestroy(),
		},
		{
			name:     "invalid unmarshal",
			baseComp: NewBaseOnCollisionDestroy(),
			data: json.RawMessage(
				`{
					"groups": [1, 2]
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseOnCollisionDestroy(),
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
			assert.Equal(t, tt.expectedComp, tt.baseComp)
		})
	}
}
