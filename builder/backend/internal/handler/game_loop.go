package handler

import (
	"fmt"
	"time"

	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/base"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/collisionsystem"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/controlmanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/event"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/eventgenerator"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/eventmanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/gamestatemanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/inputmanager"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/project"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/queue"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/simulationhandler"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager"
)

// The game loop is where all the command and event processing happens
func GameLoop() {
	cmdQueue := queue.GetCommandQueue()
	evtQueue := queue.GetEventQueue()

	evtManager := eventmanager.Get()
	inputManager := inputmanager.Get()
	gamestateManager := gamestatemanager.Get()

	evtGeneratorRegistry := eventgenerator.GetEventGeneratorRegistry()
	simulationHandlerRegistry := simulationhandler.GetSimulationHandlerRegistry()

	collisionEvtQueue := queue.GetCollisionEventQueue()
	collisionSystem := collisionsystem.Get()

	controlManager := controlmanager.Get()

	const FPS = 60
	frameStep := 1.0 / FPS

	curFrameStart := time.Now()
	prevFrameStart := curFrameStart

	// load scene and set for gamestate manager before loop start
	err := initializeGame(gamestateManager)
	if err != nil {
		ls.Handle(
			diagnostic.NewDiagnostic(
				diagnostic.Level_Error,
				"failed to initialize gameloop",
			).ForAudience(diagnostic.Audience_Developer).WithError(err),
		)
		return
	}

	running := true

	for running {
		curFrameStart = time.Now()
		dt := curFrameStart.Sub(prevFrameStart).Seconds()
		prevFrameStart = curFrameStart

		// process commands and update states
		commandsProcessed := 0
		for cmdQueue.Length() > 0 && commandsProcessed < base.MaxCommandsProcessablePerFrame {
			diag := cmdQueue.ConsumeCommand()
			ls.Handle(diag)
			commandsProcessed++
		}

		// checks if the controlManager is activated and can execute the frame or not
		if !controlManager.CanExecuteFrame() {
			inputManager.ResetKeyStates()
		} else {

			// parse through all input states and the game scene and emit relevant events
			gameobjects, err := gamestateManager.ListGameobjects()
			if err != nil {
				ls.Handle(
					diagnostic.NewDiagnostic(
						diagnostic.Level_Error,
						"error listing gameobjects",
					).ForAudience(diagnostic.Audience_Developer).WithError(err),
				)
			} else {
				for input, state := range inputManager.GetAllStates() {
					if state != inputmanager.KeyState_Down {
						continue
					}
					for _, gameobject := range gameobjects {
						for _, comp := range gameobject.ListComponents() {
							if comp.HandlesInput(input) {
								generator, found := evtGeneratorRegistry.GetValue(comp.GetComponentName())
								if !found {
									ls.Handle(
										diagnostic.NewDiagnostic(
											diagnostic.Level_Warn,
											fmt.Sprintf("generator for component %s not found", comp.GetComponentName()),
										).ForAudience(diagnostic.Audience_Developer).ForComponent(comp.GetComponentName()),
									)
									continue
								}
								eventCtx := eventgenerator.EventGeneratorCtx{
									GameobjectID: gameobject.GetID(),
									Component:    comp,
									InputKey:     input,
								}
								events, diag := generator.GenerateEvents(eventCtx)
								if diag != nil {
									ls.Handle(diag)
									continue
								}
								for _, evt := range events {
									evtQueue.Ingest(evt)
								}
							}
						}
					}
				}
			}

			// process the events
			eventsProcessed := 0
			eventsProcessed = processEvents(evtQueue, evtManager, eventsProcessed, dt)

			// perform simulations
			gameobjects, err = gamestateManager.ListGameobjects()
			if err != nil {
				ls.Handle(
					diagnostic.NewDiagnostic(
						diagnostic.Level_Error,
						"error listing gameobjects",
					).ForAudience(diagnostic.Audience_Developer).WithError(err),
				)
			} else {
				for _, gameobject := range gameobjects {
					for _, comp := range gameobject.ListComponents() {
						handler, found := simulationHandlerRegistry.GetValue(comp.GetComponentName())
						if !found {
							// ls.Warn().Msgf("generator for component %s not found", comp.GetComponentName())
							continue
						}
						simulationCtx := simulationhandler.SimulatorCtx{
							GameobjectID: gameobject.GetID(),
							Component:    comp,
							Dt:           dt,
						}
						events, diag := handler.Simulate(simulationCtx)
						if diag != nil {
							ls.Handle(diag)
							continue
						}
						for _, event := range events {
							evtQueue.Ingest(event)
						}
					}
				}
			}

			// process the simulation events
			eventsProcessed = processEvents(evtQueue, evtManager, eventsProcessed, dt)

			// detect collisions
			gameobjects, err = gamestateManager.ListGameobjects()
			if err != nil {
				ls.Handle(
					diagnostic.NewDiagnostic(
						diagnostic.Level_Error,
						"error listing gameobjects",
					).ForAudience(diagnostic.Audience_Developer).WithError(err),
				)
			} else {
				for outerIdx := 0; outerIdx < len(gameobjects); outerIdx++ {
					for innerIdx := outerIdx + 1; innerIdx < len(gameobjects); innerIdx++ {
						detected, diag := collisionSystem.DetectCollision(gameobjects[innerIdx], gameobjects[outerIdx])
						ls.Handle(diag)
						if detected {
							/*
								Ingest the event in both the queues so that the resolution can be done on priority without hindrance of maxProcessing from a separate queue.
								While the main eventQueue can listen for the CollisionOccuredEvent and trigger the respective component handlers.
								This will enable collision resolution as priority while still unblocking the events that would be triggered from this Event
							*/
							collisionEvtQueue.Ingest(&event.CollisionOccuredEvent{
								Obj1_ID: gameobjects[innerIdx].GetID(),
								Obj2_ID: gameobjects[outerIdx].GetID(),
							})
							evtQueue.Ingest(&event.CollisionOccuredEvent{
								Obj1_ID: gameobjects[innerIdx].GetID(),
								Obj2_ID: gameobjects[outerIdx].GetID(),
							})
						}
					}
				}
			}

			// resolve collisions
			for collisionEvtQueue.Length() > 0 {
				event, err := collisionEvtQueue.ConsumeEvent()
				if err != nil {
					continue
				}
				evts, diag := collisionSystem.Handle(event, dt)
				ls.Handle(diag)
				for _, evt := range evts {
					evtQueue.Ingest(evt)
				}
			}

			// process pending events
			_ = processEvents(evtQueue, evtManager, eventsProcessed, dt)
		}

		gamestate, err := gamestateManager.GetGameState()
		if err != nil {
			ls.Handle(
				diagnostic.NewDiagnostic(
					diagnostic.Level_Error,
					"error fetching gamestate",
				).ForAudience(diagnostic.Audience_Developer).WithError(err),
			)
		}

		resp := models.EventResponse{
			Success: true,
			Msg:     "gamestate",
			Data:    gamestate,
		}
		queue.GetRespQueue().Push(resp)

		if rem := time.Since(curFrameStart).Seconds(); rem < frameStep {
			time.Sleep(time.Duration((frameStep - rem) * float64(time.Second)))
		}
	}
}

// process the events pushed to the event queue
func processEvents(
	evtQueue *queue.EventQueue,
	evtManager *eventmanager.EventManager,
	eventsProcessed int,
	dt float64,
) int {
	for evtQueue.Length() > 0 && eventsProcessed < base.MaxEventsProcessablePerFrame {
		event, err := evtQueue.ConsumeEvent()
		if err != nil {
			continue
		}
		handlers, found := evtManager.GetHandler(event.GetEventName())
		if !found {
			ls.Handle(
				diagnostic.NewDiagnostic(
					diagnostic.Level_Error,
					"no handler found for event",
				).ForAudience(diagnostic.Audience_Developer).WithError(err),
			)
			continue
		}
		for _, handler := range handlers {
			events, diag := handler.Handle(event, dt)
			if diag != nil {
				ls.Handle(diag)
				continue
			}
			for _, evt := range events {
				evtQueue.Ingest(evt)
			}
		}
		eventsProcessed++
	}
	return eventsProcessed
}

func initializeGame(gamestateManager *gamestatemanager.GameStateManager) error {
	scene, err := project.GetActiveProject().LoadGameSceneByParentAndName("", projectmanager.GameFile)
	if err != nil {
		return err
	}

	if err := gamestateManager.LoadScene(scene); err != nil {
		return err
	}

	return nil
}
