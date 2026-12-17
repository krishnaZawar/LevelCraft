package gamestatemanager

import (
	"errors"
	"sync"

	"github.com/krishnaZawar/LevelCraft/utils/gameobject"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager"
)

var ErrNoGamesceneLoaded = errors.New("error: No gamescene loaded in the editor")

// GameStateManager is a thread safe manager
// used to hold and update the state of the game
type GameStateManager struct {
	mu sync.RWMutex
	// gameobject.id -> gameobject mapping
	gamescene *projectmanager.GameScene
}

func NewGameStateManager() *GameStateManager {
	return &GameStateManager{
		gamescene: nil,
	}
}

// Adds a new gameobject to the scene
func (gsm *GameStateManager) AddGameobject(obj *gameobject.Gameobject) error {
	gsm.mu.Lock()
	defer gsm.mu.Unlock()
	if gsm.gamescene == nil {
		return ErrNoGamesceneLoaded
	}
	gsm.gamescene.Gameobjects[obj.GetID()] = obj
	return nil
}

// Deletes a gameobject from the scene
func (gsm *GameStateManager) DeleteGameobject(id string) error {
	gsm.mu.Lock()
	defer gsm.mu.Unlock()
	if gsm.gamescene == nil {
		return ErrNoGamesceneLoaded
	}
	delete(gsm.gamescene.Gameobjects, id)
	return nil
}

// list all the gameobjects in the scene
func (gsm *GameStateManager) ListGameobjects() ([]*gameobject.Gameobject, error) {
	gsm.mu.RLock()
	defer gsm.mu.RUnlock()
	if gsm.gamescene == nil {
		return nil, ErrNoGamesceneLoaded
	}
	objs := []*gameobject.Gameobject{}
	for _, obj := range gsm.gamescene.Gameobjects {
		objs = append(objs, obj)
	}
	return objs, nil
}

// fetches a gameobject from the scene
func (gsm *GameStateManager) GetGameobject(id string) (bool, *gameobject.Gameobject, error) {
	gsm.mu.RLock()
	defer gsm.mu.RUnlock()
	if gsm.gamescene == nil {
		return false, nil, ErrNoGamesceneLoaded
	}
	obj, ok := gsm.gamescene.Gameobjects[id]
	return ok, obj, nil
}

// returns the entire gamestate of the scene
func (gsm *GameStateManager) GetGameState() ([]gameobject.GameobjectDetails, error) {
	gsm.mu.RLock()
	defer gsm.mu.RUnlock()
	if gsm.gamescene == nil {
		return nil, ErrNoGamesceneLoaded
	}
	state := []gameobject.GameobjectDetails{}

	for _, obj := range gsm.gamescene.Gameobjects {
		state = append(state, obj.GetGameobjectDetails())
	}

	return state, nil
}

// Loads the scene for editor updates
func (gsm *GameStateManager) LoadScene(scene *projectmanager.GameScene) error {
	gsm.mu.Lock()
	defer gsm.mu.Unlock()
	if scene == nil {
		return errors.New("error: Nil gamescene passed")
	}
	gsm.gamescene = scene
	return nil
}

func (gsm *GameStateManager) CloseScene() {
	gsm.mu.Lock()
	defer gsm.mu.Unlock()
	gsm.gamescene = nil
}

var gsm = NewGameStateManager()

func Get() *GameStateManager {
	return gsm
}
