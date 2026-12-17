package project

import (
	"sync"

	"github.com/krishnaZawar/LevelCraft/utils/projectmanager"
)

type ActiveProjectManager struct {
	mu            sync.RWMutex
	activeProject projectmanager.Project
}

func newActiveProjectManager() *ActiveProjectManager {
	return &ActiveProjectManager{
		activeProject: nil,
	}
}

func (apm *ActiveProjectManager) SetActiveProject(proj projectmanager.Project) {
	apm.mu.Lock()
	defer apm.mu.Unlock()
	apm.activeProject = proj
}

func (apm *ActiveProjectManager) GetActiveProject() projectmanager.Project {
	apm.mu.RLock()
	defer apm.mu.RUnlock()
	return apm.activeProject
}

func (apm *ActiveProjectManager) CloseActiveProject() {
	apm.mu.Lock()
	defer apm.mu.Unlock()
	apm.activeProject = nil
}

var activeProjectManager = newActiveProjectManager()

func GetActiveProjectManager() *ActiveProjectManager {
	return activeProjectManager
}
