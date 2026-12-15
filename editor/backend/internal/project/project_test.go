package project

import (
	"sync"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/projectmanager"
)

func TestNewActiveProjectManager(t *testing.T) {
	apm := newActiveProjectManager()

	if apm == nil {
		t.Fatal("expected ActiveProjectManager, got nil")
	}

	if apm.GetActiveProject() != nil {
		t.Fatal("expected active project to be nil initially")
	}
}

func TestSetActiveProject(t *testing.T) {
	apm := newActiveProjectManager()

	var proj projectmanager.Project

	apm.SetActiveProject(proj)

	if got := apm.GetActiveProject(); got != proj {
		t.Error("expected active project to match the set project")
	}
}

func TestReplaceActiveProject(t *testing.T) {
	apm := newActiveProjectManager()

	var first projectmanager.Project
	var second projectmanager.Project

	apm.SetActiveProject(first)
	apm.SetActiveProject(second)

	if got := apm.GetActiveProject(); got != second {
		t.Error("expected active project to be replaced")
	}
}

func TestSetActiveProjectToNil(t *testing.T) {
	apm := newActiveProjectManager()

	var proj projectmanager.Project

	apm.SetActiveProject(proj)
	apm.SetActiveProject(nil)

	if got := apm.GetActiveProject(); got != nil {
		t.Error("expected active project to be nil")
	}
}

func TestConcurrentAccess(t *testing.T) {
	apm := newActiveProjectManager()

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 100; j++ {
				apm.SetActiveProject(nil)
				apm.GetActiveProject()
			}
		}()
	}

	wg.Wait()
}
