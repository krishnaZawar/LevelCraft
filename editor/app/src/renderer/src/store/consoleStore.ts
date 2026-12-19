import { create } from 'zustand'
import { openLogStream, type LogStream } from '../api/gameLogApi'
import { isOrchestratorAvailable } from '../api/orchestratorApi'
import type { LevelFilter, LogEntry } from './consoleLogs'

// Matches the orchestrator's own per-run cap. Keeping more here would only
// hold rows the orchestrator has already dropped from its replay.
const MAX_ENTRIES = 2000

interface ConsoleStoreState {
  entries: LogEntry[]
  // whether the stream is attached, shown as a dot in the console heading
  connected: boolean
  // panel open or collapsed to its heading
  open: boolean
  // group identical messages into one row with a count
  collapse: boolean
  levels: LevelFilter

  connect: () => void
  disconnect: () => void
  clear: () => void
  toggleOpen: () => void
  setOpen: (open: boolean) => void
  toggleCollapse: () => void
  toggleLevel: (level: keyof LevelFilter) => void
}

// Held outside the store: it is a live connection, not state to render, and
// replacing it would make every subscriber re-render.
let stream: LogStream | null = null

export const useConsoleStore = create<ConsoleStoreState>((set) => ({
  entries: [],
  connected: false,
  open: false,
  collapse: true,
  levels: { info: true, warn: true, error: true },

  connect: () => {
    if (stream !== null || !isOrchestratorAvailable()) return
    try {
      stream = openLogStream({
        onOpen: () => set({ connected: true }),
        onError: () => set({ connected: false }),
        onEntry: (entry) =>
          set((state) => {
            // The orchestrator replays its buffer on connect, and EventSource
            // reconnects on its own, so the same entry can arrive twice.
            if (state.entries.some((existing) => existing.seq === entry.seq)) {
              return state
            }
            const entries = [...state.entries, entry]
            return {
              entries: entries.length > MAX_ENTRIES ? entries.slice(-MAX_ENTRIES) : entries
            }
          })
      })
    } catch {
      // Running without an orchestrator is a supported way to open the
      // editor; the console just stays empty.
      set({ connected: false })
    }
  },

  disconnect: () => {
    stream?.close()
    stream = null
    set({ connected: false })
  },

  clear: () => set({ entries: [] }),

  toggleOpen: () => set((state) => ({ open: !state.open })),

  setOpen: (open) => set({ open }),

  toggleCollapse: () => set((state) => ({ collapse: !state.collapse })),

  toggleLevel: (level) =>
    set((state) => {
      const levels = { ...state.levels, [level]: !state.levels[level] }
      // Turning the last one off would leave a console that looks broken
      // rather than filtered, so the last enabled level stays on.
      if (!Object.values(levels).some(Boolean)) return state
      return { levels }
    })
}))

// Starts a fresh console for a new run. The orchestrator clears its own
// buffer at the same moment, so the two stay in step.
export function resetConsoleForRun(): void {
  const { clear, connect, setOpen } = useConsoleStore.getState()
  clear()
  connect()
  setOpen(true)
}
