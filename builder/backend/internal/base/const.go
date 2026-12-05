package base

const ServiceName = "game-builder"

// Command names
const (
	Command_SetExecutionState = "SetExecutionStateCommand"

	Command_KeyDown = "KeyDownCommand"
	Command_KeyUp   = "KeyUpCommand"
)

// Event names
const (
	Event_MoveEvent              = "MoveEvent"
	Event_CollisionOccuredEvent  = "CollisionOccuredEvent"
	Event_DestroyGameobjectEvent = "DestroyGameobjectEvent"
	Event_DamageEvent            = "DamageEvent"
)

const (
	// max number of events that can be processed in one frame
	MaxEventsProcessablePerFrame = 1000

	// max number of commands that can be processed in one frame
	MaxCommandsProcessablePerFrame = 100
)
