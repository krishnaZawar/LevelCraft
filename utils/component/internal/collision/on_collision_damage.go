package collision

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/krishnaZawar/LevelCraft/utils/component/base"
	"github.com/krishnaZawar/LevelCraft/utils/component/internal/models"
)

var (
	ErrDamageNotPositive       = fmt.Errorf("ComponentError: damage cannot be configured as negative or zero")
	ErrCoolDownNotPositive     = fmt.Errorf("ComponentError: cooldown cannot be configured as negative or zero")
	ErrConfigsListNotFound     = fmt.Errorf("ComponentError: configs list not found")
	NewErrDuplicateGroupConfig = func(group string) error {
		return fmt.Errorf("ComponentError: duplicate group configuration found for %s", group)
	}
)

// Holds the damage config for a group
type DamageConfig struct {
	GroupName  string `json:"groupName"`  // group which should take the damage
	Damage     int    `json:"damage"`     // damage amount
	CoolDownMs int    `json:"coolDownMs"` // cooldown time in milliseconds for next attack attempt

	LastAttackTime time.Time `json:"-"`
}

// validates the config object
func (d DamageConfig) validate() error {
	if d.Damage <= 0 {
		return ErrDamageNotPositive
	}
	if d.CoolDownMs <= 0 {
		return ErrCoolDownNotPositive
	}
	return nil
}

// Sets damage configurations for different groups based on the objects requirements
// only one config per group can exist
type OnCollisionDamage struct {
	// map[groupName] -> groupConfig
	configs map[string]DamageConfig
}

// intermediary structure of OnCollisionDamage used for marshalling and unmarshalling component details
type onCollisionDamageJSON struct {
	Configs []DamageConfig `json:"configs"`
}

// internal function used to register the base component copy with the componentRegistry
func NewBaseOnCollisionDamage() *OnCollisionDamage {
	return &OnCollisionDamage{
		configs: map[string]DamageConfig{},
	}
}

// fetches the damage config for the configured group (if any)
func (ocd *OnCollisionDamage) GetDamageConfig(groupName string) (DamageConfig, bool) {
	cfg, found := ocd.configs[groupName]
	if !found {
		return DamageConfig{}, false
	}

	return cfg, true
}

// sets the last attack time for the component to track attack cooldowns for controlled damage behaviours
func (ocd *OnCollisionDamage) SetLastAttackTime(groupName string, attackTime time.Time) error {
	cfg, found := ocd.configs[groupName]
	if !found {
		return fmt.Errorf("damage config not found for group %s", groupName)
	}

	cfg.LastAttackTime = attackTime
	ocd.configs[groupName] = cfg
	return nil
}

// Returns the name of the component
func (ocd *OnCollisionDamage) GetComponentName() string {
	return base.ComponentName_OnCollisionDamage
}

// Returns a snapshot of the complete data stored in the component
func (ocd *OnCollisionDamage) GetComponentDetails() models.ComponentDetails {
	configs := []DamageConfig{}

	for _, cfg := range ocd.configs {
		configs = append(configs, cfg)
	}
	data := onCollisionDamageJSON{
		Configs: configs,
	}
	byteData, _ := json.Marshal(data)
	return models.ComponentDetails{
		Name: ocd.GetComponentName(),
		Data: json.RawMessage(byteData),
	}
}

// Build component from provided details
func (ocd *OnCollisionDamage) BuildFromDetails(data json.RawMessage) error {
	var componentData onCollisionDamageJSON
	if err := json.Unmarshal(data, &componentData); err != nil {
		return err
	}

	if componentData.Configs == nil {
		return ErrConfigsListNotFound
	}

	configs := map[string]DamageConfig{}

	for _, cfg := range componentData.Configs {
		if err := cfg.validate(); err != nil {
			return fmt.Errorf("damage config validation failed for %s: %w", cfg.GroupName, err)
		}

		if _, exists := configs[cfg.GroupName]; exists {
			return NewErrDuplicateGroupConfig(cfg.GroupName)
		}

		configs[cfg.GroupName] = cfg
	}

	ocd.configs = configs

	return nil
}

// no interaction possible
func (ocd *OnCollisionDamage) HandlesInput(input string) bool {
	return false
}

var _ models.Component = &OnCollisionDamage{}
