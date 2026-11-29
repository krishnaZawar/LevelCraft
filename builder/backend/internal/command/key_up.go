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

const factory_KeyUpCommandFactory = "KeyUpCommandFactory"

// KeyUpCommand indicates that a keyboard key was released and inputManager needs to be updated
type KeyUpCommand struct {
	// injected managers for handling and breaking down of commands into events
	inputManager *inputmanager.InputManager

	KeyName string `json:"keyName"` // identifier of the key released
}

// returns the command name of KeyUpCommand
func (kuc *KeyUpCommand) GetCommandName() string {
	return base.Command_KeyUp
}

// break down the command into events based on the game semantics
func (kuc *KeyUpCommand) Handle() *diagnostic.Diagnostic {
	// pass through the interpreter and handle command
	err := kuc.inputManager.SetInputState(kuc.KeyName, inputmanager.KeyState_Up)
	if err != nil {
		return diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			fmt.Sprintf("failed to set key state up for %s", kuc.KeyName),
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(kuc.GetCommandName())
	}
	return diagnostic.NewDiagnostic(
		diagnostic.Level_Info,
		fmt.Sprintf("%s key released", kuc.KeyName),
	).ForAudience(diagnostic.Audience_User)
}

// CommandFactory to convert request to KeyUpCommand type
type KeyUpCommandFactory struct {
	inputmanager *inputmanager.InputManager // used to inject the inputmanager into the command
}

func NewKeyUpCommandFactory(inputManager *inputmanager.InputManager) *KeyUpCommandFactory {
	return &KeyUpCommandFactory{
		inputmanager: inputManager,
	}
}

// converts the incoming commandRequest to KeyUpCommand
func (kucf *KeyUpCommandFactory) NewCommand(details json.RawMessage) (models.Command, *diagnostic.Diagnostic) {
	var comm *KeyUpCommand
	if err := json.Unmarshal(details, &comm); err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"failed to unmarshal command",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(factory_KeyUpCommandFactory)
	}
	comm.inputManager = kucf.inputmanager
	return comm, nil
}

var _ models.Command = &KeyUpCommand{}
var _ models.CommandFactory = &KeyUpCommandFactory{}
