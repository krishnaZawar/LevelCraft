import { ORCHESTRATOR_UNAVAILABLE_MESSAGE, isOrchestratorAvailable } from './orchestratorApi'
import type { LogEntry } from '../store/consoleLogs'

const ORCHESTRATOR_BASE_URL = window.api?.orchestrator.getBaseUrl() ?? ''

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
// The orchestrator replays what the run has logged so far before sending
// anything new, so opening the console partway through a run still shows
// everything. EventSource reconnects on its own if the stream drops.
export function openLogStream(handlers: LogStreamHandlers): LogStream {
  if (!isOrchestratorAvailable()) {
    throw new Error(ORCHESTRATOR_UNAVAILABLE_MESSAGE)
  }

  const source = new EventSource(`${ORCHESTRATOR_BASE_URL}/game/logs`)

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
