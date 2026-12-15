package projectmanager

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/project"
)

func TestFileBasedProjectManager_CreateProject(t *testing.T) {
	root := t.TempDir()
	manager := &FileBasedProjectManager{}

	projectName := "test-project"
	projectPath := filepath.Join(root, projectName)

	handle, err := manager.CreateProject(root, projectName)
	if err != nil {
		t.Fatalf("CreateProject() error = %v", err)
	}

	if handle == nil {
		t.Fatal("CreateProject() returned a nil project handle")
	}

	// Verify that the project directory was created.
	info, err := os.Stat(projectPath)
	if err != nil {
		t.Fatalf("project directory was not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("project path is not a directory")
	}

	// Verify that project initialization created the expected files.
	for _, file := range []string{"project.json", "scene.json"} {
		filePath := filepath.Join(projectPath, file)
		if _, err := os.Stat(filePath); err != nil {
			t.Errorf("expected file %q to exist: %v", file, err)
		}
	}

	// Verify that the returned handle is usable.
	projectHandle, ok := handle.(*project.FileBasedProject)
	if !ok {
		t.Fatal("CreateProject() returned an unexpected project implementation")
	}
	if err := projectHandle.ValidateProject(); err != nil {
		t.Errorf("created project failed validation: %v", err)
	}
}

func TestFileBasedProjectManager_CreateProject_ExistingDirectory(t *testing.T) {
	root := t.TempDir()
	projectName := "existing-project"
	projectPath := filepath.Join(root, projectName)

	if err := os.Mkdir(projectPath, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	manager := &FileBasedProjectManager{}

	handle, err := manager.CreateProject(root, projectName)
	if err == nil {
		t.Fatal("CreateProject() expected an error for an existing directory")
	}

	if handle != nil {
		t.Fatal("CreateProject() should return a nil handle on failure")
	}

	// The existing directory should remain untouched.
	info, statErr := os.Stat(projectPath)
	if statErr != nil {
		t.Fatalf("existing directory was unexpectedly removed: %v", statErr)
	}
	if !info.IsDir() {
		t.Fatal("existing project path is no longer a directory")
	}
}

func TestFileBasedProjectManager_CreateProject_InvalidParent(t *testing.T) {
	root := filepath.Join(t.TempDir(), "non-existent-parent")
	manager := &FileBasedProjectManager{}

	handle, err := manager.CreateProject(root, "test-project")
	if err == nil {
		t.Fatal("CreateProject() expected an error for a non-existent parent directory")
	}

	if handle != nil {
		t.Fatal("CreateProject() should return a nil handle on failure")
	}
}

func TestFileBasedProjectManager_LoadProject(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(t *testing.T, path string)
		expectError bool
	}{
		{
			name: "valid project",
			setup: func(t *testing.T, path string) {
				t.Helper()

				handle := project.NewFileBasedProject(path, nil)
				if err := handle.InitializeProject("test-project"); err != nil {
					t.Fatalf("failed to initialize test project: %v", err)
				}
			},
		},
		{
			name: "missing project metadata",
			setup: func(t *testing.T, path string) {
				t.Helper()

				if err := os.WriteFile(
					filepath.Join(path, "scene.json"),
					[]byte("[]"),
					0644,
				); err != nil {
					t.Fatalf("failed to create scene file: %v", err)
				}
			},
			expectError: true,
		},
		{
			name: "invalid project metadata",
			setup: func(t *testing.T, path string) {
				t.Helper()

				if err := os.WriteFile(
					filepath.Join(path, "project.json"),
					[]byte("{invalid json}"),
					0644,
				); err != nil {
					t.Fatalf("failed to create project metadata: %v", err)
				}
			},
			expectError: true,
		},
		{
			name: "missing scene file",
			setup: func(t *testing.T, path string) {
				t.Helper()

				handle := project.NewFileBasedProject(path, nil)
				if err := handle.InitializeProject("test-project"); err != nil {
					t.Fatalf("failed to initialize test project: %v", err)
				}

				if err := os.Remove(filepath.Join(path, "scene.json")); err != nil {
					t.Fatalf("failed to remove scene file: %v", err)
				}
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			tt.setup(t, root)

			manager := &FileBasedProjectManager{}

			handle, err := manager.LoadProject(root)

			if tt.expectError {
				if err == nil {
					t.Fatal("LoadProject() expected an error")
				}
				if handle != nil {
					t.Fatal("LoadProject() should return a nil handle on failure")
				}
				return
			}

			if err != nil {
				t.Fatalf("LoadProject() error = %v", err)
			}
			if handle == nil {
				t.Fatal("LoadProject() returned a nil project handle")
			}
		})
	}
}

func TestFileBasedProjectManager_LoadProject_NonExistentPath(t *testing.T) {
	root := filepath.Join(t.TempDir(), "non-existent-project")
	manager := &FileBasedProjectManager{}

	handle, err := manager.LoadProject(root)
	if err == nil {
		t.Fatal("LoadProject() expected an error for a non-existent path")
	}

	if handle != nil {
		t.Fatal("LoadProject() should return a nil handle on failure")
	}
}
