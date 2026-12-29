package projectmanager

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/project"
	"github.com/krishnaZawar/LevelCraft/utils/projectmanager/internal/scene"
)

func TestValidateProjectName(t *testing.T) {
	tests := []struct {
		name        string
		projectName string
		wantErr     bool
	}{
		{name: "simple name", projectName: "MyProject"},
		{name: "name with numbers", projectName: "Project123"},
		{name: "name with hyphens", projectName: "My-Project"},
		{name: "name with underscores", projectName: "My_Project"},
		{name: "name with dots", projectName: "My.Project"},
		{name: "single character", projectName: "A"},
		{name: "maximum length", projectName: strings.Repeat("a", 255)},

		{name: "empty name", projectName: "", wantErr: true},
		{name: "starts with number", projectName: "123Project", wantErr: true},
		{name: "starts with underscore", projectName: "_Project", wantErr: true},
		{name: "starts with hyphen", projectName: "-Project", wantErr: true},
		{name: "starts with dot", projectName: ".Project", wantErr: true},
		{name: "contains whitespace", projectName: "My Project", wantErr: true},
		{name: "contains special characters", projectName: "My@Project", wantErr: true},
		{name: "contains path separator", projectName: "My/Project", wantErr: true},
		{name: "exceeds maximum length", projectName: strings.Repeat("a", 256), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProjectName(tt.projectName)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateProjectName(%q) error = %v, wantErr %v",
					tt.projectName, err, tt.wantErr)
			}
		})
	}
}

func TestFileBasedProjectManager_CreateProject(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		root := t.TempDir()
		manager := NewFileBasedProjectManager(nil)

		handle, err := manager.CreateProject(root, "test-project")
		if err != nil {
			t.Fatalf("CreateProject() error = %v", err)
		}
		if handle == nil {
			t.Fatal("CreateProject() returned nil project")
		}

		projectPath := filepath.Join(root, "test-project")

		if info, err := os.Stat(projectPath); err != nil || !info.IsDir() {
			t.Fatalf("project directory was not created: %v", err)
		}

		expectedPaths := []string{
			filepath.Join(projectPath, ".levelcraft", "project.json"),
			filepath.Join(projectPath, "scenes", scene.GameFile),
		}

		for _, path := range expectedPaths {
			if _, err := os.Stat(path); err != nil {
				t.Errorf("expected project file %q to exist: %v", path, err)
			}
		}

		if err := handle.ValidateProject(); err != nil {
			t.Errorf("created project failed validation: %v", err)
		}
	})

	t.Run("invalid name", func(t *testing.T) {
		root := t.TempDir()
		manager := NewFileBasedProjectManager(nil)

		handle, err := manager.CreateProject(root, "../invalid")
		if err == nil {
			t.Fatal("CreateProject() expected an error for an invalid name")
		}
		if handle != nil {
			t.Fatal("CreateProject() returned a project handle on failure")
		}

		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatalf("ReadDir() error = %v", err)
		}
		if len(entries) != 0 {
			t.Fatalf("expected no directory to be created, got %d entries", len(entries))
		}
	})

	t.Run("existing destination", func(t *testing.T) {
		root := t.TempDir()
		projectPath := filepath.Join(root, "existing-project")

		if err := os.Mkdir(projectPath, 0750); err != nil {
			t.Fatalf("Mkdir() error = %v", err)
		}

		manager := NewFileBasedProjectManager(nil)
		handle, err := manager.CreateProject(root, "existing-project")

		if err == nil {
			t.Fatal("CreateProject() expected an error for an existing destination")
		}
		if handle != nil {
			t.Fatal("CreateProject() returned a project handle on failure")
		}

		info, err := os.Stat(projectPath)
		if err != nil {
			t.Fatalf("existing directory was unexpectedly removed: %v", err)
		}
		if !info.IsDir() {
			t.Fatal("existing destination is no longer a directory")
		}
	})

	t.Run("non-existent parent", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "missing-parent")
		manager := NewFileBasedProjectManager(nil)

		handle, err := manager.CreateProject(root, "test-project")
		if err == nil {
			t.Fatal("CreateProject() expected an error for a non-existent parent")
		}
		if handle != nil {
			t.Fatal("CreateProject() returned a project handle on failure")
		}
	})
}

func TestFileBasedProjectManager_LoadProject(t *testing.T) {
	t.Run("valid project", func(t *testing.T) {
		root := t.TempDir()
		manager := NewFileBasedProjectManager(nil)

		_, err := manager.CreateProject(root, "test-project")
		if err != nil {
			t.Fatalf("CreateProject() error = %v", err)
		}

		projectPath := filepath.Join(root, "test-project")
		handle, err := manager.LoadProject(projectPath)
		if err != nil {
			t.Fatalf("LoadProject() error = %v", err)
		}
		if handle == nil {
			t.Fatal("LoadProject() returned nil project")
		}
	})

	tests := []struct {
		name  string
		setup func(t *testing.T, path string)
	}{
		{
			name:  "missing metadata directory",
			setup: func(t *testing.T, path string) {},
		},
		{
			name: "metadata directory is a file",
			setup: func(t *testing.T, path string) {
				if err := os.WriteFile(
					filepath.Join(path, ".levelcraft"),
					[]byte("not a directory"),
					0600,
				); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "missing metadata file",
			setup: func(t *testing.T, path string) {
				if err := os.Mkdir(filepath.Join(path, ".levelcraft"), 0750); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "invalid metadata JSON",
			setup: func(t *testing.T, path string) {
				metadataDir := filepath.Join(path, ".levelcraft")
				if err := os.Mkdir(metadataDir, 0750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(
					filepath.Join(metadataDir, "project.json"),
					[]byte("{invalid json}"),
					0600,
				); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "missing scene directory",
			setup: func(t *testing.T, path string) {
				t.Helper()

				handle := project.NewFileBasedProject(path, nil)
				if err := handle.InitializeProject("test-project"); err != nil {
					t.Fatal(err)
				}

				if err := os.RemoveAll(filepath.Join(path, "scenes")); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "missing scene file",
			setup: func(t *testing.T, path string) {
				t.Helper()

				handle := project.NewFileBasedProject(path, nil)
				if err := handle.InitializeProject("test-project"); err != nil {
					t.Fatal(err)
				}

				if err := os.Remove(
					filepath.Join(path, "scenes", scene.GameFile),
				); err != nil {
					t.Fatal(err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			projectPath := filepath.Join(root, "test-project")
			if err := os.Mkdir(projectPath, 0750); err != nil {
				t.Fatal(err)
			}

			tt.setup(t, projectPath)

			manager := NewFileBasedProjectManager(nil)
			handle, err := manager.LoadProject(projectPath)

			if err == nil {
				t.Fatal("LoadProject() expected an error")
			}
			if handle != nil {
				t.Fatal("LoadProject() returned a project handle on failure")
			}
		})
	}
}

func TestFileBasedProjectManager_LoadProject_NonExistentPath(t *testing.T) {
	manager := NewFileBasedProjectManager(nil)
	path := filepath.Join(t.TempDir(), "non-existent-project")

	handle, err := manager.LoadProject(path)
	if err == nil {
		t.Fatal("LoadProject() expected an error for a non-existent path")
	}
	if handle != nil {
		t.Fatal("LoadProject() returned a project handle on failure")
	}
}

func TestFileBasedProjectManager_DeleteProject(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		root := t.TempDir()
		projectPath := filepath.Join(root, "test-project")

		manager := NewFileBasedProjectManager(nil)
		if _, err := manager.CreateProject(root, "test-project"); err != nil {
			t.Fatalf("CreateProject() error = %v", err)
		}

		if err := manager.DeleteProject(projectPath); err != nil {
			t.Fatalf("DeleteProject() error = %v", err)
		}

		if _, err := os.Stat(projectPath); !os.IsNotExist(err) {
			t.Fatalf("expected project directory to be deleted, stat error = %v", err)
		}

		if _, err := os.Stat(root); err != nil {
			t.Fatalf("parent directory should remain: %v", err)
		}
	})

	t.Run("non-existent path", func(t *testing.T) {
		manager := NewFileBasedProjectManager(nil)
		path := filepath.Join(t.TempDir(), "missing-project")

		if err := manager.DeleteProject(path); err != nil {
			t.Fatalf("DeleteProject() error = %v", err)
		}
	})
}

func TestFileBasedProjectManager_DuplicateProject(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		root := t.TempDir()
		manager := NewFileBasedProjectManager(nil)

		source, err := manager.CreateProject(root, "source-project")
		if err != nil {
			t.Fatalf("failed to create source project: %v", err)
		}

		sourcePath := filepath.Join(root, "source-project")
		destinationPath := filepath.Join(root, "duplicate-project")

		duplicate, err := manager.DuplicateProject(root, "duplicate-project", source)
		if err != nil {
			t.Fatalf("DuplicateProject() error = %v", err)
		}
		if duplicate == nil {
			t.Fatal("DuplicateProject() returned nil project")
		}

		if _, err := os.Stat(filepath.Join(destinationPath, ".levelcraft", "project.json")); err != nil {
			t.Errorf("duplicated project metadata missing: %v", err)
		}

		if _, err := os.Stat(filepath.Join(destinationPath, "scenes", scene.GameFile)); err != nil {
			t.Errorf("duplicated scene file missing: %v", err)
		}

		if err := duplicate.ValidateProject(); err != nil {
			t.Errorf("duplicated project failed validation: %v", err)
		}

		if _, err := os.Stat(sourcePath); err != nil {
			t.Fatalf("source project was unexpectedly removed: %v", err)
		}
	})

	t.Run("nil source project", func(t *testing.T) {
		root := t.TempDir()
		manager := NewFileBasedProjectManager(nil)

		handle, err := manager.DuplicateProject(root, "duplicate-project", nil)
		if err == nil {
			t.Fatal("DuplicateProject() expected an error for a nil source")
		}
		if handle != nil {
			t.Fatal("DuplicateProject() returned a project handle on failure")
		}

		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("expected no destination to be created, got %d entries", len(entries))
		}
	})

	t.Run("existing destination", func(t *testing.T) {
		root := t.TempDir()
		manager := NewFileBasedProjectManager(nil)

		source, err := manager.CreateProject(root, "source-project")
		if err != nil {
			t.Fatal(err)
		}

		destinationPath := filepath.Join(root, "existing-project")
		if err := os.Mkdir(destinationPath, 0750); err != nil {
			t.Fatal(err)
		}

		handle, err := manager.DuplicateProject(root, "existing-project", source)
		if err == nil {
			t.Fatal("DuplicateProject() expected an error for an existing destination")
		}
		if handle != nil {
			t.Fatal("DuplicateProject() returned a project handle on failure")
		}

		info, err := os.Stat(destinationPath)
		if err != nil {
			t.Fatalf("existing destination was unexpectedly removed: %v", err)
		}
		if !info.IsDir() {
			t.Fatal("existing destination is no longer a directory")
		}
	})

	t.Run("source scene load failure cleans destination", func(t *testing.T) {
		root := t.TempDir()
		manager := NewFileBasedProjectManager(nil)

		_, err := manager.CreateProject(root, "source-project")
		if err != nil {
			t.Fatal(err)
		}

		sourcePath := filepath.Join(root, "source-project")
		scenePath := filepath.Join(sourcePath, "scenes", scene.GameFile)

		if err := os.WriteFile(scenePath, []byte("{invalid json}"), 0600); err != nil {
			t.Fatal(err)
		}

		source, err := manager.LoadProject(sourcePath)
		if err != nil {
			t.Fatalf("LoadProject() unexpectedly rejected existing scene file: %v", err)
		}

		destinationPath := filepath.Join(root, "duplicate-project")
		handle, err := manager.DuplicateProject(root, "duplicate-project", source)

		if err == nil {
			t.Fatal("DuplicateProject() expected an error when loading the source scene")
		}
		if handle != nil {
			t.Fatal("DuplicateProject() returned a project handle on failure")
		}

		if _, err := os.Stat(destinationPath); !os.IsNotExist(err) {
			t.Fatalf("destination was not cleaned up, stat error = %v", err)
		}
	})
}
