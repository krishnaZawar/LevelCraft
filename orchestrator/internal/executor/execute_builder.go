package executor

import (
	"os"

	"github.com/krishnaZawar/LevelCraft/orchestrator/internal/base"
	"github.com/krishnaZawar/LevelCraft/orchestrator/internal/entity"
	"github.com/krishnaZawar/LevelCraft/orchestrator/internal/gamelog"
)

// starts the builder backend for the game scene at scenePath
// The scene is a CLI arg and never reloaded: one scene per process
//
// logs, when given, collects the run's user-facing diagnostics on their way
// to the terminal so the editor's console can show them.
func StartBuilderBackend(scenePath string, logs *gamelog.Store) (*entity.Process, error) {
	return startAndWaitHealthy(base.Process_BuilderBackend, func() entity.CommandConfig {
		comm := builderBackendConfig(getRandomPort(), scenePath)
		if logs != nil {
			comm.Stdout = gamelog.NewWriter(os.Stdout, logs)
		}
		return comm
	}, base.BackendStartupTimeout)
}

// starts the builder frontend, pointing it at the given builder backend
func StartBuilderFrontend(backendURI string) (*entity.Process, error) {
	return startAndWaitHealthy(base.Process_BuilderFrontend, func() entity.CommandConfig {
		port := getRandomPort()
		comm := builderFrontendConfig(port)
		comm.Env = []string{
			base.EnvBuilderBackendURL + "=" + backendURI,
			base.EnvBuilderPingPort + "=" + port,
		}
		return comm
	}, base.FrontendStartupTimeout)
}

func builderBackendConfig(port string, projectPath string) entity.CommandConfig {
	return entity.CommandConfig{
		Pwd:  "../builder/backend",
		Name: "go",
		Args: []string{"run", "cmd/main.go", "--port", port, "--project-path", projectPath},
		Port: port,
	}
}

func builderFrontendConfig(port string) entity.CommandConfig {
	return entity.CommandConfig{ //nolint:gosec // no hardcoded credentials; Pwd is a filesystem working directory
		Pwd:  "../builder/app",
		Name: "npm",
		Args: []string{"run", "dev"},
		Port: port,
	}
}
