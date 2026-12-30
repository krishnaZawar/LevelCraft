// Types shared between the main process, preload bridge, and renderer.
// Kept as plain relative imports (no path alias) since main/preload/renderer
// are three separate build targets and only the renderer has an alias
// resolver configured for its own source tree.

// A project the editor has opened before. This is the editor's own history,
// not project data: the backend owns a project's metadata and layout, and
// the name here is simply its folder's.
export interface ProjectSummary {
  name: string
  path: string
  lastOpenedAt: string
}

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
    /** Projects opened before, newest first; ones since removed are dropped. */
    list: () => Promise<ProjectSummary[]>
    /** Records a project as opened. Called once the backend has accepted it. */
    recordOpened: (path: string) => Promise<ProjectSummary>
    /** Drops a project from the history, for one the backend will not open. */
    forget: (path: string) => Promise<void>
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
