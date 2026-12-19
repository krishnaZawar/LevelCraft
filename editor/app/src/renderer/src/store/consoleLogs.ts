// One user-facing log line from a game run, as the orchestrator sends it.
export interface LogEntry {
  seq: number
  level: string
  timestamp: string
  message: string
  gameobjectId?: string
  componentName?: string
  source?: string
  error?: string
}

export const LOG_LEVELS = ['info', 'warn', 'error'] as const
export type LogLevel = (typeof LOG_LEVELS)[number]

export type LevelFilter = Record<LogLevel, boolean>

// A row as the console draws it. With collapsing on, one row can stand for
// several identical entries, which is what keeps a per-frame warning from
// burying everything else.
export interface LogRow {
  entry: LogEntry
  count: number
}

// anything the builder sends that is not a level we draw is treated as info
export function levelOf(entry: LogEntry): LogLevel {
  return (LOG_LEVELS as readonly string[]).includes(entry.level)
    ? (entry.level as LogLevel)
    : 'info'
}

export function countsByLevel(entries: LogEntry[]): Record<LogLevel, number> {
  const counts: Record<LogLevel, number> = { info: 0, warn: 0, error: 0 }
  for (const entry of entries) {
    counts[levelOf(entry)] += 1
  }
  return counts
}

// What makes two entries "the same log" for collapsing. The object and
// component are part of it, so the same warning about two different objects
// stays two rows: which object is the useful half of the message.
function identityOf(entry: LogEntry): string {
  return [levelOf(entry), entry.message, entry.gameobjectId ?? '', entry.componentName ?? ''].join(
    '\u0000'
  )
}

// Rows to draw, oldest first.
//
// A collapsed group sits where it last happened, not where it first did.
// This is a live tail that follows its own bottom, so a message repeating
// now has to reappear at the bottom; leaving it in place would tick a
// counter somewhere off screen and look like nothing happened.
export function visibleRows(entries: LogEntry[], levels: LevelFilter, collapse: boolean): LogRow[] {
  const kept = entries.filter((entry) => levels[levelOf(entry)])
  if (!collapse) {
    return kept.map((entry) => ({ entry, count: 1 }))
  }

  // A Map keeps insertion order, so deleting before setting is what moves a
  // repeated group to the end.
  const groups = new Map<string, LogRow>()
  for (const entry of kept) {
    const identity = identityOf(entry)
    const existing = groups.get(identity)
    groups.delete(identity)
    groups.set(identity, { entry, count: (existing?.count ?? 0) + 1 })
  }
  return [...groups.values()]
}

// Reads as a clock rather than a date: every entry belongs to the run you
// are watching, so the date is noise.
export function formatLogTime(timestamp: string): string {
  const at = new Date(timestamp)
  if (Number.isNaN(at.getTime())) return ''
  const pad = (value: number, size = 2): string => String(value).padStart(size, '0')
  return `${pad(at.getHours())}:${pad(at.getMinutes())}:${pad(at.getSeconds())}.${pad(at.getMilliseconds(), 3)}`
}
