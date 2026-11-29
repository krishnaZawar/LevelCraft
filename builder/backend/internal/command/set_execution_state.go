package command

import (
	"encoding/json"
	"fmt"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/controlmanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
)

const factory_SetExecutionStateCommandFactory = "SetExecutionStateCommandFactory"

// SetExecutionStateCommand updates and manages the control managers internal state to control frame execution
type SetExecutionStateCommand struct {
	controlManager *controlmanager.ControlManager
	ExecutionState controlmanager.ExecutionState `json:"executionState"`
}

// returns the command name of SetExecutionStateCommand
func (sesc *SetExecutionStateCommand) GetCommandName() string {
	return base.Command_SetExecutionState
}

// handle sets the execution state for the control manager
func (sesc *SetExecutionStateCommand) Handle() *diagnostic.Diagnostic {
	err := sesc.controlManager.SetExecutionState(sesc.ExecutionState)
	if err != nil {
		return diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			fmt.Sprintf("failed to set execution state to %s", sesc.ExecutionState),
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(sesc.GetCommandName())
	}
	return diagnostic.NewDiagnostic(
		diagnostic.Level_Info,
		fmt.Sprintf("execution state set to %s", sesc.ExecutionState),
	).ForAudience(diagnostic.Audience_User)
}

// CommandFactory to convert request to SetExecutionStateCommand type
type SetExecutionStateCommandFactory struct {
	controlManager *controlmanager.ControlManager // used to inject the controlmanager into the command
}

func NewSetExecutionStateCommandFactory(controlManager *controlmanager.ControlManager) *SetExecutionStateCommandFactory {
	return &SetExecutionStateCommandFactory{
		controlManager: controlManager,
	}
}

// converts the incoming commandRequest to SetExecutionStateCommand
func (sescf *SetExecutionStateCommandFactory) NewCommand(details json.RawMessage) (models.Command, *diagnostic.Diagnostic) {
	var comm *SetExecutionStateCommand
	if err := json.Unmarshal(details, &comm); err != nil {
		return nil, diagnostic.NewDiagnostic(
			diagnostic.Level_Error,
			"failed to unmarshal command",
		).ForAudience(diagnostic.Audience_Developer).WithError(err).AtSource(factory_SetExecutionStateCommandFactory)
	}
	comm.controlManager = sescf.controlManager
	return comm, nil
}

var _ models.Command = &SetExecutionStateCommand{}
var _ models.CommandFactory = &SetExecutionStateCommandFactory{}
