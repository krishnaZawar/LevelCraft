//nolint:dupl
/*
The files will see to be duplicate for the commands but the separation is maintained because
the scope of their work is different and they should not be converted to a factory because that will
blur the readability of the functionalities.

The suppression of lint is intentional
*/
package command

import (
	"encoding/json"
	"fmt"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/inputmanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
)

const factory_KeyDownCommandFactory = "KeyDownCommandFactory"

// KeyDownCommand indicates that a keyboard key was pressed and action needs to be taken
type KeyDownCommand struct {
	// injected managers for handling and breaking down of commands into events
	inputManager *inputmanager.InputManager

	KeyName string `json:"keyName"` // identifier of the key pressed
}

// returns the command name of KeyDownCommand
func (kdc *KeyDownCommand) GetCommandName() string {
	return base.Command_KeyDown
}

// break down the command into events based on the game semantics
func (kdc *KeyDownCommand) Handle() *diagnostic.Diagnostic {
	// pass through the interpreter and handle command
	err := kdc.inputManager.SetInputState(kdc.KeyName, inputmanager.KeyState_Down)
	if err != nil {
		return diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			fmt.Sprintf("failed to set key state down for %s", kdc.KeyName),
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(kdc.GetCommandName())
	}
	return diagnostic.NewDiagnostic(
		diagnostic.Level_Info,
		fmt.Sprintf("%s key pressed", kdc.KeyName),
	).ForAudience(diagnostic.Audience_User)
}

// CommandFactory to convert request to KeyDownCommand type
type KeyDownCommandFactory struct {
	inputmanager *inputmanager.InputManager // used to inject the inputmanager into the command
}

func NewKeyDownCommandFactory(inputManager *inputmanager.InputManager) *KeyDownCommandFactory {
	return &KeyDownCommandFactory{
		inputmanager: inputManager,
	}
}

// converts the incoming commandRequest to KeyDownCommand
func (kdcf *KeyDownCommandFactory) NewCommand(details json.RawMessage) (models.Command, *diagnostic.Diagnostic) {
	var comm *KeyDownCommand
	if err := json.Unmarshal(details, &comm); err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"failed to unmarshal command",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(factory_KeyDownCommandFactory)
	}
	comm.inputManager = kdcf.inputmanager
	return comm, nil
}

var _ models.Command = &KeyDownCommand{}
var _ models.CommandFactory = &KeyDownCommandFactory{}
