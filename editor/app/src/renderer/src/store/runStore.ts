import { create } from 'zustand'
import { toast } from 'sonner'
import { deleteProject as apiDeleteProject, prepareProjectRun } from '../api/projectApi'
import { getGameStatus, runGame, stopGame } from '../api/orchestratorApi'
import { resetConsoleForRun } from './consoleStore'

// Polled rather than pushed: the orchestrator has no channel back here, and a
// run can end unseen — the player window closing, or the builder crashing.
const STATUS_POLL_INTERVAL_MS = 1500

export type RunStatus = 'idle' | 'starting' | 'running' | 'stopping'

interface RunStoreState {
  status: RunStatus

  run: () => Promise<void>
  stop: () => Promise<void>
}

let pollTimer: ReturnType<typeof setInterval> | null = null
let activeTempProjectPath: string | null = null

function stopPolling(): void {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

// Never throws: this runs on paths already handling a failure, and a stuck
// temp folder shouldn't mask whatever went wrong first.
async function clearTempProject(): Promise<void> {
  const path = activeTempProjectPath
  activeTempProjectPath = null
  if (path) {
    try {
      await apiDeleteProject(path)
    } catch (err) {
      console.error('failed to delete the temporary game project:', (err as Error).message)
    }
  }
  try {
    await window.api.game.clearTempProject()
  } catch (err) {
    console.error('failed to clear the temporary game project slot:', (err as Error).message)
  }
}

export const useRunStore = create<RunStoreState>((set, get) => ({
  status: 'idle',

  run: async () => {
    if (get().status !== 'idle') return
    set({ status: 'starting' })

    try {
      // Throwaway copy of the active project + current in-memory scene.
      const slot = await window.api.game.allocateTempProject()
      activeTempProjectPath = slot.path
      await prepareProjectRun(slot.parentPath, slot.name)
      await runGame(slot.path)
      // The orchestrator clears its own buffer for the new run, so the
      // console starts empty too rather than showing the last run's logs.
      resetConsoleForRun()
    } catch (err) {
      await clearTempProject()
      set({ status: 'idle' })
      toast.error("Couldn't run the game", { description: (err as Error).message })
      return
    }

    set({ status: 'running' })

    stopPolling()
    // setInterval expects a void callback, so the async work is kicked off
    // inside it rather than handed to it.
    const poll = async (): Promise<void> => {
      // Only 'running' is worth asking about; stop() knows the answer.
      if (get().status !== 'running') return
      try {
        const { running } = await getGameStatus()
        if (running) return
      } catch {
        // Unreachable means nothing is managing the run either, so treat it
        // the same as the run ending.
      }
      stopPolling()
      await clearTempProject()
      set({ status: 'idle' })
    }

    pollTimer = setInterval(() => void poll(), STATUS_POLL_INTERVAL_MS)
  },

  stop: async () => {
    const status = get().status
    if (status === 'idle' || status === 'stopping') return

    stopPolling()
    set({ status: 'stopping' })

    try {
      await stopGame()
    } catch (err) {
      toast.error("Couldn't stop the game", { description: (err as Error).message })
    }

    await clearTempProject()
    set({ status: 'idle' })
  }
}))
