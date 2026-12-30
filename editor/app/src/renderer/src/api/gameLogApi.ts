import type { LogEntry } from '../store/consoleLogs'

// The editor backend serves these, not the orchestrator. The builder writes
// its user-facing diagnostics to stdout, which the orchestrator wires to the
// editor backend's stdin when it spawns a run, so the logs reach this app
// from its own backend like everything else does.
const EDITOR_BACKEND_BASE_URL = window.api?.backend.getBaseUrl() ?? 'http://localhost:3000'

export interface LogStreamHandlers {
  onEntry: (entry: LogEntry) => void
  // fired once the buffered entries have been replayed, so the console can
  // tell "caught up" from "still filling"
  onReady?: () => void
  onOpen?: () => void
  onError?: () => void
}

export interface LogStream {
  close: () => void
}

// Subscribes to the current run's user-facing logs.
//
// The backend replays what the run has logged so far before sending anything
// new, so opening the console partway through a run still shows everything.
// EventSource reconnects on its own if the stream drops.
export function openLogStream(handlers: LogStreamHandlers): LogStream {
  const source = new EventSource(`${EDITOR_BACKEND_BASE_URL}/game/logs`)

  source.addEventListener('open', () => handlers.onOpen?.())

  source.addEventListener('log', (event) => {
    try {
      handlers.onEntry(JSON.parse((event as MessageEvent<string>).data) as LogEntry)
    } catch {
      // a single malformed entry should not tear the stream down
    }
  })

  source.addEventListener('ready', () => handlers.onReady?.())

  source.addEventListener('error', () => handlers.onError?.())

  return {
    close: () => source.close()
  }
}
