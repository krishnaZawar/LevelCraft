// Types shared between the main process, preload bridge, and renderer.
// Kept as plain relative imports (no path alias) since main/preload/renderer
// are three separate build targets and only the renderer has an alias
// resolver configured for its own source tree.

export interface ProjectManifest {
  id: string
  name: string
  schemaVersion: number
  createdAt: string
  lastOpenedAt: string
}

export interface ProjectSummary {
  id: string
  name: string
  path: string
  lastOpenedAt: string
}

export type ProjectOperationError = 'invalid-project' | 'io-error'

export type ProjectApiResult =
  | { ok: true; project: ProjectSummary }
  | { ok: false; error: ProjectOperationError; message: string }

// Slot for a throwaway run project. The editor backend creates/deletes the
// project at `path`; main only reserves the parent dir + a unique name.
export interface TempProjectSlot {
  /** Parent directory passed to /project/prepare-run as `path`. */
  parentPath: string
  /** Folder name passed to /project/prepare-run as `name`. */
  name: string
  /** Full project directory: parentPath/name — what the orchestrator runs. */
  path: string
}

export type MenuAction = 'new-project' | 'open-project' | 'close-project' | 'save-project'

export interface LevelCraftApi {
  platform: NodeJS.Platform
  project: {
    getRoot: () => Promise<string>
    list: () => Promise<ProjectSummary[]>
    openFromPath: (path: string) => Promise<ProjectApiResult>
    browseForFolder: () => Promise<string | null>
  }
  window: {
    maximize: () => void
    unmaximize: () => void
    minimize: () => void
    reload: () => void
    toggleDevTools: () => void
    toggleFullscreen: () => void
  }
  backend: {
    // Sync IPC: main already resolved this before creating the window.
    getBaseUrl: () => string
  }
  orchestrator: {
    // Sync IPC: main resolved this before the window. Empty when the app was
    // started outside the orchestrator, so no game can be run.
    getBaseUrl: () => string
  }
  game: {
    // Reserves a unique temp project path; backend create/delete own the files.
    allocateTempProject: () => Promise<TempProjectSlot>
    // Best-effort local rm if a run left a folder behind (e.g. app quit).
    clearTempProject: () => Promise<void>
  }
  menu: {
    onAction: (callback: (action: MenuAction) => void) => void
    notifyProjectOpen: (isOpen: boolean) => void
  }
}
