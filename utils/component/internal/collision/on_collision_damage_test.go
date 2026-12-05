package collision

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/stretchr/testify/assert"
)

func Test_GetDamageConfig(t *testing.T) {
	t.Run("config exists", func(t *testing.T) {
		expected := DamageConfig{
			GroupName:  "group-a",
			Damage:     10,
			CoolDownMs: 10,
		}

		comp := &OnCollisionDamage{
			configs: map[string]DamageConfig{
				"group-a": expected,
			},
		}

		found, ok := comp.GetDamageConfig("group-a")

		assert.Equal(t, true, ok)
		assert.Equal(t, expected, found)
	})

	t.Run("config does not exist", func(t *testing.T) {
		comp := &OnCollisionDamage{
			configs: map[string]DamageConfig{},
		}

		found, ok := comp.GetDamageConfig("non-existent-group")
		assert.Equal(t, false, ok)
		assert.Equal(t, DamageConfig{}, found)
	})

}

func Test_SetLastAttackTime(t *testing.T) {
	t.Run("config exists for group", func(t *testing.T) {
		groupName := "group-a"
		damage, cooldown := 10, 10
		comp := &OnCollisionDamage{
			configs: map[string]DamageConfig{
				groupName: {
					GroupName:  groupName,
					Damage:     damage,
					CoolDownMs: cooldown,
				},
			},
		}
		attackTime := time.Date(
			2026, time.December, 5, 7, 30, 30, 0, time.UTC,
		)

		err := comp.SetLastAttackTime(groupName, attackTime)
		assert.Nil(t, err)

		expectedDamageCfg := DamageConfig{
			GroupName:      groupName,
			Damage:         damage,
			CoolDownMs:     cooldown,
			LastAttackTime: attackTime,
		}

		foundDamageCfg, ok := comp.GetDamageConfig(groupName)
		assert.Equal(t, true, ok)

		assert.Equal(t, expectedDamageCfg, foundDamageCfg)
	})
	t.Run("config does not exist for group", func(t *testing.T) {
		comp := &OnCollisionDamage{
			configs: map[string]DamageConfig{},
		}
		attackTime := time.Date(
			2026, time.December, 5, 7, 30, 30, 0, time.UTC,
		)

		err := comp.SetLastAttackTime("non-existent-group", attackTime)
		assert.NotNil(t, err)
	})
}

func Test_MarshalAndUnmarshalOnCollisionDamage(t *testing.T) {
	expected := &OnCollisionDamage{
		configs: map[string]DamageConfig{
			"group-a": {
				GroupName:  "group-a",
				Damage:     10,
				CoolDownMs: 10,
			},
			"group-b": {
				GroupName:  "group-b",
				Damage:     20,
				CoolDownMs: 10,
			},
		},
	}

	found := NewBaseOnCollisionDamage()

	details := expected.GetComponentDetails()
	err := found.BuildFromDetails(details.Data)
	assert.Nil(t, err)

	assert.Equal(t, base.ComponentName_OnCollisionDamage, details.Name)
	assert.Equal(t, expected, found)
}

func Test_UnmarshalOnCollisionDamage(t *testing.T) {
	tests := []struct {
		name         string
		baseComp     *OnCollisionDamage
		data         json.RawMessage
		expectedErr  bool
		expectedComp *OnCollisionDamage
	}{
		{
			name:     "valid unmarshal with configs added",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{
					"configs": [
						{"groupName": "group-a", "damage": 10, "coolDownMs": 10},
						{"groupName": "group-b", "damage": 20, "coolDownMs": 10}
					]
				}`,
			),
			expectedErr: false,
			expectedComp: &OnCollisionDamage{
				configs: map[string]DamageConfig{
					"group-a": {
						GroupName:  "group-a",
						Damage:     10,
						CoolDownMs: 10,
					},
					"group-b": {
						GroupName:  "group-b",
						Damage:     20,
						CoolDownMs: 10,
					},
				},
			},
		},
		{
			name:     "valid unmarshal with empty configs list",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{
					"configs": []
				}`,
			),
			expectedErr: false,
			expectedComp: &OnCollisionDamage{
				configs: map[string]DamageConfig{},
			},
		},
		{
			name:     "valid unmarshal with single config",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{
					"configs": [
						{"groupName": "group-a", "damage": 5, "coolDownMs": 10}
					]
				}`,
			),
			expectedErr: false,
			expectedComp: &OnCollisionDamage{
				configs: map[string]DamageConfig{
					"group-a": {
						GroupName:  "group-a",
						Damage:     5,
						CoolDownMs: 10,
					},
				},
			},
		},
		{
			name:     "valid unmarshal with no configs list passed",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseOnCollisionDamage(),
		},
		{
			name:     "valid unmarshal with null configs list",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{
					"configs": null
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseOnCollisionDamage(),
		},
		{
			name:     "invalid unmarshal",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{
					"configs": [
						{"groupName": "group-a", "damage": "invalid"}
					]
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseOnCollisionDamage(),
		},
		{
			name:     "invalid unmarshal with zero damage",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{
					"configs": [
						{"groupName": "group-a", "damage": 0}
					]
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseOnCollisionDamage(),
		},
		{
			name:     "invalid unmarshal with negative damage",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{
					"configs": [
						{"groupName": "group-a", "damage": -10}
					]
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseOnCollisionDamage(),
		},
		{
			name:     "invalid unmarshal with duplicate group configs",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{
					"configs": [
						{"groupName": "group-a", "damage": 10, "coolDownMs": 10},
						{"groupName": "group-a", "damage": 20, "coolDownMs": 10}
					]
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseOnCollisionDamage(),
		},
		{
			name:     "invalid unmarshal with zero coolDownMs",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{
					"configs": [
						{"groupName": "group-a", "damage": 10, "coolDownMs": 0}
					]
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseOnCollisionDamage(),
		},
		{
			name:     "invalid unmarshal with negative coolDownMs",
			baseComp: NewBaseOnCollisionDamage(),
			data: json.RawMessage(
				`{
					"configs": [
						{"groupName": "group-a", "damage": 10, "coolDownMs": -1}
					]
				}`,
			),
			expectedErr:  true,
			expectedComp: NewBaseOnCollisionDamage(),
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
