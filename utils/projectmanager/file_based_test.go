package projectmanager

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/project"
)

func Test_ValidateProjectName(t *testing.T) {
	tests := []struct {
		name        string
		projectName string
		wantErr     bool
	}{
		// Valid project names
		{
			name:        "simple name",
			projectName: "MyProject",
		},
		{
			name:        "name with numbers",
			projectName: "Project123",
		},
		{
			name:        "name with hyphens",
			projectName: "My-Project",
		},
		{
			name:        "name with underscores",
			projectName: "My_Project",
		},
		{
			name:        "name with dots",
			projectName: "My.Project",
		},
		{
			name:        "single character name",
			projectName: "A",
		},
		{
			name:        "maximum length name",
			projectName: strings.Repeat("a", 255),
		},

		// Invalid project names
		{
			name:        "empty name",
			projectName: "",
			wantErr:     true,
		},
		{
			name:        "starts with a number",
			projectName: "123Project",
			wantErr:     true,
		},
		{
			name:        "starts with underscore",
			projectName: "_Project",
			wantErr:     true,
		},
		{
			name:        "starts with hyphen",
			projectName: "-Project",
			wantErr:     true,
		},
		{
			name:        "starts with dot",
			projectName: ".Project",
			wantErr:     true,
		},
		{
			name:        "contains whitespace",
			projectName: "My Project",
			wantErr:     true,
		},
		{
			name:        "contains special characters",
			projectName: "My@Project",
			wantErr:     true,
		},
		{
			name:        "contains path separator",
			projectName: "My/Project",
			wantErr:     true,
		},
		{
			name:        "exceeds maximum length",
			projectName: strings.Repeat("a", 256),
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProjectName(tt.projectName)

			if (err != nil) != tt.wantErr {
				t.Errorf("validateProjectName(%q) error = %v, wantErr %v",
					tt.projectName, err, tt.wantErr)
			}
		})
	}
}

func TestCreateProject_InvalidName(t *testing.T) {
	root := t.TempDir()

	manager := NewFileBasedProjectManager(nil)

	_, err := manager.CreateProject(root, "../Invalid")
	if err == nil {
		t.Fatal("expected error for invalid project name")
	}

	entries, readErr := os.ReadDir(root)
	if readErr != nil {
		t.Fatalf("failed to read temporary directory: %v", readErr)
	}

	if len(entries) != 0 {
		t.Fatalf("expected no project directory to be created, got %d entries", len(entries))
	}
}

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

	if err := os.Mkdir(projectPath, 0750); err != nil {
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
					0600,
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
					0600,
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

func TestFileBasedProjectManager_DeleteProject(t *testing.T) {
	t.Run("success delete", func(t *testing.T) {
		root := t.TempDir()
		projectName := "test-project"
		projectPath := filepath.Join(root, projectName)

		manager := &FileBasedProjectManager{}

		// Create a project to delete.
		if err := os.Mkdir(projectPath, 0750); err != nil {
			t.Fatalf("failed to create test project directory: %v", err)
		}

		if err := os.WriteFile(
			filepath.Join(projectPath, "project.json"),
			[]byte("{}"),
			0600,
		); err != nil {
			t.Fatalf("failed to create project file: %v", err)
		}

		if err := manager.DeleteProject(projectPath); err != nil {
			t.Fatalf("DeleteProject() error = %v", err)
		}

		if _, err := os.Stat(projectPath); !os.IsNotExist(err) {
			t.Fatalf("expected project directory to be deleted, stat error = %v", err)
		}
	})

	t.Run("delete non existent path", func(t *testing.T) {
		root := t.TempDir()
		projectPath := filepath.Join(root, "non-existent-project")

		manager := &FileBasedProjectManager{}

		if err := manager.DeleteProject(projectPath); err != nil {
			t.Fatalf("DeleteProject() expected no error for non-existent path, got: %v", err)
		}
	})

	t.Run("delete preserves parent directory", func(t *testing.T) {
		root := t.TempDir()
		projectPath := filepath.Join(root, "test-project")

		manager := &FileBasedProjectManager{}

		if err := os.Mkdir(projectPath, 0750); err != nil {
			t.Fatalf("failed to create test project directory: %v", err)
		}

		if err := manager.DeleteProject(projectPath); err != nil {
			t.Fatalf("DeleteProject() error = %v", err)
		}

		if _, err := os.Stat(root); err != nil {
			t.Fatalf("parent directory should remain untouched: %v", err)
		}

		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatalf("failed to read parent directory: %v", err)
		}

		if len(entries) != 0 {
			t.Fatalf("expected parent directory to be empty, got %d entries", len(entries))
		}
	})
}

func TestFileBasedProjectManager_DuplicateProject(t *testing.T) {
	root := t.TempDir()
	manager := &FileBasedProjectManager{}

	sourceName := "source-project"
	duplicateName := "duplicated-project"

	// Create the source project.
	source, err := manager.CreateProject(root, sourceName)
	if err != nil {
		t.Fatalf("failed to create source project: %v", err)
	}

	sourcePath := filepath.Join(root, sourceName)
	duplicatePath := filepath.Join(root, duplicateName)

	// Duplicate the source project.
	handle, err := manager.DuplicateProject(root, duplicateName, source)
	if err != nil {
		t.Fatalf("DuplicateProject() error = %v", err)
	}

	if handle == nil {
		t.Fatal("DuplicateProject() returned a nil project handle")
	}

	// Verify that the duplicated project directory was created.
	info, err := os.Stat(duplicatePath)
	if err != nil {
		t.Fatalf("duplicated project directory was not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("duplicated project path is not a directory")
	}

	// Verify that the duplicated project contains the expected files.
	for _, file := range []string{"project.json", "scene.json"} {
		filePath := filepath.Join(duplicatePath, file)
		if _, err := os.Stat(filePath); err != nil {
			t.Errorf("expected file %q to exist in duplicated project: %v", file, err)
		}
	}

	// Verify that the returned handle is usable.
	projectHandle, ok := handle.(*project.FileBasedProject)
	if !ok {
		t.Fatal("DuplicateProject() returned an unexpected project implementation")
	}

	if err := projectHandle.ValidateProject(); err != nil {
		t.Errorf("duplicated project failed validation: %v", err)
	}

	// Verify that the source project remains untouched.
	if _, err := os.Stat(sourcePath); err != nil {
		t.Fatalf("source project was unexpectedly modified or removed: %v", err)
	}
}

func TestFileBasedProjectManager_DuplicateProject_NilProject(t *testing.T) {
	root := t.TempDir()
	manager := &FileBasedProjectManager{}

	handle, err := manager.DuplicateProject(root, "duplicated-project", nil)
	if err == nil {
		t.Fatal("DuplicateProject() expected an error for a nil project")
	}

	if handle != nil {
		t.Fatal("DuplicateProject() should return a nil handle on failure")
	}

	// Verify that no project directory was created.
	entries, readErr := os.ReadDir(root)
	if readErr != nil {
		t.Fatalf("failed to read temporary directory: %v", readErr)
	}

	if len(entries) != 0 {
		t.Fatalf("expected no project directory to be created, got %d entries", len(entries))
	}
}

func TestFileBasedProjectManager_DuplicateProject_ExistingDirectory(t *testing.T) {
	root := t.TempDir()
	manager := &FileBasedProjectManager{}

	// Create the source project.
	source, err := manager.CreateProject(root, "source-project")
	if err != nil {
		t.Fatalf("failed to create source project: %v", err)
	}

	// Create an existing destination directory.
	destinationPath := filepath.Join(root, "existing-project")
	if err := os.Mkdir(destinationPath, 0750); err != nil {
		t.Fatalf("failed to create destination directory: %v", err)
	}

	handle, err := manager.DuplicateProject(root, "existing-project", source)
	if err == nil {
		t.Fatal("DuplicateProject() expected an error for an existing destination")
	}

	if handle != nil {
		t.Fatal("DuplicateProject() should return a nil handle on failure")
	}

	// Verify that the existing destination directory remains untouched.
	info, statErr := os.Stat(destinationPath)
	if statErr != nil {
		t.Fatalf("existing destination directory was unexpectedly removed: %v", statErr)
	}

	if !info.IsDir() {
		t.Fatal("existing destination path is no longer a directory")
	}
}
