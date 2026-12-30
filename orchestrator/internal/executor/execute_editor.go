package executor

import (
	"io"

	"github.com/krishnaZawar/LevelCraft/orchestrator/internal/base"
	"github.com/krishnaZawar/LevelCraft/orchestrator/internal/entity"
)

// starts the editor backend
//
// userLogs, when given, becomes the process's stdin: the read end of the
// pipe a builder writes its user-facing diagnostics to. The editor reads
// that stream itself and serves it to its console.
func StartEditorBackend(userLogs io.Reader) (*entity.Process, error) {
	return startAndWaitHealthy(base.Process_EditorBackend, func() entity.CommandConfig {
		comm := editorBackendConfig(getRandomPort())
		comm.Stdin = userLogs
		return comm
	}, base.BackendStartupTimeout)
}

// starts the editor frontend, pointing it at the editor backend and at the
// orchestrator's control API, which it uses to ask for game runs
func StartEditorFrontend(backendURI string, orchestratorURI string) (*entity.Process, error) {
	return startAndWaitHealthy(base.Process_EditorFrontend, func() entity.CommandConfig {
		port := getRandomPort()
		comm := editorFrontendConfig(port)
		comm.Env = []string{
			base.EnvEditorBackendURL + "=" + backendURI,
			base.EnvEditorPingPort + "=" + port,
			base.EnvOrchestratorURL + "=" + orchestratorURI,
		}
		return comm
	}, base.FrontendStartupTimeout)
}

func editorBackendConfig(port string) entity.CommandConfig {
	return entity.CommandConfig{ //nolint:gosec // no hardcoded credentials; Pwd is a filesystem working directory
		Pwd:  "../editor/backend",
		Name: "go",
		Args: []string{"run", "cmd/main.go", "--port", port},
		Port: port,
	}
}

func editorFrontendConfig(port string) entity.CommandConfig {
	return entity.CommandConfig{ //nolint:gosec // no hardcoded credentials; Pwd is a filesystem working directory
		Pwd:  "../editor/app",
		Name: "npm",
		Args: []string{"run", "dev"},
		Port: port,
	}
}
