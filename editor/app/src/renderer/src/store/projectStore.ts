import { create } from 'zustand'
import { type ProjectSummary } from '../../../shared/project'
import { isBackendReachable, loadGame } from '../api/gameApi'
import {
  closeProject as apiCloseProject,
  createProject as apiCreateProject,
  isValidProjectName,
  loadProject as apiLoadProject
} from '../api/projectApi'

interface ProjectStoreState {
  activeProject: ProjectSummary | null
  projects: ProjectSummary[]
  isLoading: boolean
  /** Set only by refreshProjects — "the list itself couldn't load." */
  listError: string | null
  /** Set by createProject/openProject — scoped to that one action. */
  error: string | null
  backendReachable: boolean | null
  // Lifted out of the dialog component so the native File menu (and its
  // Cmd+N accelerator) can open it too, not just its own trigger button.
  isNewProjectDialogOpen: boolean

  checkBackend: () => Promise<void>
  refreshProjects: () => Promise<void>
  createProject: (name: string) => Promise<boolean>
  openProject: (project: ProjectSummary) => Promise<boolean>
  openProjectFromPath: (path: string) => Promise<boolean>
  closeProject: () => Promise<void>
  setNewProjectDialogOpen: (open: boolean) => void
}

// ponytail: avoid node:path in the renderer; getRoot is already OS-native.
function joinPath(root: string, name: string): string {
  const sep = root.includes('\\') ? '\\' : '/'
  return `${root.replace(/[/\\]$/, '')}${sep}${name}`
}

async function closeBackendProjectIfOpen(): Promise<void> {
  if (!useProjectStore.getState().activeProject) return
  try {
    await apiCloseProject()
  } catch {
    // Best effort: a failed close shouldn't block opening another project.
  }
}

export const useProjectStore = create<ProjectStoreState>((set, get) => ({
  activeProject: null,
  projects: [],
  isLoading: false,
  listError: null,
  error: null,
  backendReachable: null,
  isNewProjectDialogOpen: false,

  checkBackend: async () => {
    const reachable = await isBackendReachable()
    set({ backendReachable: reachable })
  },

  refreshProjects: async () => {
    set({ isLoading: true, listError: null })
    try {
      const projects = await window.api.project.list()
      set({ projects, isLoading: false })
    } catch (err) {
      set({ listError: (err as Error).message, isLoading: false })
    }
  },

  createProject: async (name) => {
    const trimmed = name.trim()
    if (!isValidProjectName(trimmed)) {
      set({
        error:
          'Name must start with a letter and use only letters, numbers, dots, underscores, or hyphens.',
        isLoading: false
      })
      return false
    }

    set({ isLoading: true, error: null })
    await closeBackendProjectIfOpen()

    try {
      const root = await window.api.project.getRoot()
      const path = joinPath(root, trimmed)
      // The backend creates the project and makes it the active one, so
      // there is nothing to open afterwards.
      await apiCreateProject(root, trimmed)
      const project = await window.api.project.recordOpened(path)
      await loadGame()
      set({ activeProject: project, isLoading: false })
      return true
    } catch (err) {
      await get().refreshProjects()
      await get().checkBackend()
      set({ error: (err as Error).message, isLoading: false })
      return false
    }
  },

  openProject: async (project) => {
    return get().openProjectFromPath(project.path)
  },

  openProjectFromPath: async (path) => {
    set({ isLoading: true, error: null })
    await closeBackendProjectIfOpen()

    // The backend decides whether a folder is a project. Nothing is recorded
    // as opened until it has said so.
    try {
      await apiLoadProject(path)
      await loadGame()
    } catch (err) {
      // A folder it will not open is worth dropping from the history, so the
      // list stops offering something that cannot be opened.
      await window.api.project.forget(path)
      await get().refreshProjects()
      await get().checkBackend()
      set({ error: (err as Error).message, isLoading: false })
      return false
    }

    const project = await window.api.project.recordOpened(path)
    set({ activeProject: project, isLoading: false })
    return true
  },

  closeProject: async () => {
    try {
      await apiCloseProject()
    } catch (err) {
      set({ error: (err as Error).message })
      // Still clear local state so the user isn't stuck in a half-closed UI.
    }
    set({ activeProject: null, error: null })
  },

  setNewProjectDialogOpen: (open) => set({ isNewProjectDialogOpen: open })
}))
