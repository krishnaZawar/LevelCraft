import { useEffect, useLayoutEffect, useMemo, useRef } from 'react'
import {
  ChevronDown,
  CircleAlert,
  CircleX,
  Info,
  Layers,
  Terminal,
  Trash2,
  Crosshair
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'
import { useConsoleStore } from '@/store/consoleStore'
import { useEditorStore } from '@/store/editorStore'
import {
  LOG_LEVELS,
  countsByLevel,
  formatLogTime,
  levelOf,
  visibleRows,
  type LogLevel,
  type LogRow
} from '@/store/consoleLogs'

const LEVEL_ICON = {
  info: Info,
  warn: CircleAlert,
  error: CircleX
} as const

// Kept dim for info so a run that is behaving does not shout, and saturated
// for the two levels that mean something needs attention.
const LEVEL_TEXT = {
  info: 'text-muted-foreground',
  warn: 'text-primary',
  error: 'text-destructive'
} as const

const LEVEL_ACTIVE = {
  info: 'bg-muted text-foreground',
  warn: 'bg-primary/15 text-primary',
  error: 'bg-destructive/15 text-destructive'
} as const

function LevelFilterButton({
  level,
  count
}: {
  level: LogLevel
  count: number
}): React.JSX.Element {
  const enabled = useConsoleStore((state) => state.levels[level])
  const toggleLevel = useConsoleStore((state) => state.toggleLevel)
  const Icon = LEVEL_ICON[level]

  return (
    <button
      type="button"
      onClick={() => toggleLevel(level)}
      aria-pressed={enabled}
      title={`${enabled ? 'Hide' : 'Show'} ${level} messages`}
      className={cn(
        'flex h-6 items-center gap-1 rounded-md px-1.5 text-xs font-medium transition-colors',
        enabled ? LEVEL_ACTIVE[level] : 'text-muted-foreground/50 hover:text-muted-foreground'
      )}
    >
      <Icon className="size-3.5" />
      {count}
    </button>
  )
}

function LogRowItem({ row }: { row: LogRow }): React.JSX.Element {
  const selectObject = useEditorStore((state) => state.selectObject)
  const objectName = useEditorStore((state) =>
    row.entry.gameobjectId ? state.gameObjects[row.entry.gameobjectId]?.name : undefined
  )

  const level = levelOf(row.entry)
  const Icon = LEVEL_ICON[level]
  // only worth offering when the object is still in the scene: a log about
  // something destroyed mid-run has nothing left to select
  const canSelect = Boolean(row.entry.gameobjectId && objectName)

  return (
    <div
      className={cn(
        'group border-border/40 flex items-start gap-2 border-b px-3 py-1.5 font-mono text-xs',
        canSelect && 'hover:bg-accent/40 cursor-pointer'
      )}
      onClick={canSelect ? () => selectObject(row.entry.gameobjectId!) : undefined}
    >
      <Icon className={cn('mt-px size-3.5 shrink-0', LEVEL_TEXT[level])} />

      {/* One line per row, so a long error does not push everything else
          out of view. The whole text is on the row's tooltip. */}
      <span
        className="text-foreground/90 min-w-0 flex-1 truncate"
        title={row.entry.error ? `${row.entry.message} — ${row.entry.error}` : row.entry.message}
      >
        {row.entry.message}
        {row.entry.error && <span className="text-destructive/80"> &mdash; {row.entry.error}</span>}
      </span>

      {row.count > 1 && (
        <span
          className="bg-muted text-muted-foreground rounded-full px-1.5 text-[10px] leading-4 font-semibold"
          title={`${row.count} occurrences`}
        >
          {row.count}
        </span>
      )}

      {objectName && (
        <span
          className="text-muted-foreground flex shrink-0 items-center gap-1 text-[10px]"
          title={canSelect ? `Select ${objectName}` : objectName}
        >
          {canSelect && <Crosshair className="size-3 opacity-0 group-hover:opacity-100" />}
          {objectName}
          {row.entry.componentName && (
            <span className="text-muted-foreground/60">· {row.entry.componentName}</span>
          )}
        </span>
      )}

      <span className="text-muted-foreground/50 shrink-0 text-[10px] tabular-nums">
        {formatLogTime(row.entry.timestamp)}
      </span>
    </div>
  )
}

function ConsoleBody(): React.JSX.Element {
  const entries = useConsoleStore((state) => state.entries)
  const levels = useConsoleStore((state) => state.levels)
  const collapse = useConsoleStore((state) => state.collapse)

  const rows = useMemo(() => visibleRows(entries, levels, collapse), [entries, levels, collapse])

  const bottomRef = useRef<HTMLDivElement>(null)
  const viewportRef = useRef<HTMLDivElement>(null)
  // Only follow the tail while the user is already at it. Scrolling up to
  // read something should not be yanked back by the next log.
  const pinnedToBottom = useRef(true)

  useLayoutEffect(() => {
    if (pinnedToBottom.current) {
      bottomRef.current?.scrollIntoView({ block: 'end' })
    }
  }, [rows])

  if (rows.length === 0) {
    return (
      <div className="text-muted-foreground flex flex-1 flex-col items-center justify-center gap-1 text-xs">
        <Terminal className="size-5 opacity-40" />
        {entries.length === 0
          ? 'Run your game to see what it reports here.'
          : 'Nothing matches the levels you have on.'}
      </div>
    )
  }

  return (
    <ScrollArea
      className="min-h-0 flex-1"
      viewportRef={viewportRef}
      onViewportScroll={() => {
        const viewport = viewportRef.current
        if (!viewport) return
        const distanceFromBottom =
          viewport.scrollHeight - viewport.scrollTop - viewport.clientHeight
        pinnedToBottom.current = distanceFromBottom < 24
      }}
    >
      {rows.map((row) => (
        <LogRowItem key={`${row.entry.seq}-${row.entry.message}`} row={row} />
      ))}
      <div ref={bottomRef} />
    </ScrollArea>
  )
}

function ConsolePanel(): React.JSX.Element {
  const entries = useConsoleStore((state) => state.entries)
  const connected = useConsoleStore((state) => state.connected)
  const open = useConsoleStore((state) => state.open)
  const collapse = useConsoleStore((state) => state.collapse)
  const toggleOpen = useConsoleStore((state) => state.toggleOpen)
  const toggleCollapse = useConsoleStore((state) => state.toggleCollapse)
  const clear = useConsoleStore((state) => state.clear)
  const connect = useConsoleStore((state) => state.connect)
  const disconnect = useConsoleStore((state) => state.disconnect)

  useEffect(() => {
    connect()
    return disconnect
  }, [connect, disconnect])

  const counts = useMemo(() => countsByLevel(entries), [entries])

  return (
    <div className="flex h-full min-h-0 flex-col overflow-hidden">
      <div className="border-border flex items-center gap-2 border-b px-3 py-2">
        <button
          type="button"
          onClick={toggleOpen}
          aria-expanded={open}
          className="text-muted-foreground hover:text-foreground flex items-center gap-1.5 text-xs font-semibold tracking-wide uppercase transition-colors"
        >
          <Terminal className="size-3.5" />
          Console
          <ChevronDown className={cn('size-3.5 transition-transform', open ? '' : '-rotate-90')} />
        </button>

        {connected && (
          <span
            className="size-1.5 rounded-full bg-emerald-500"
            title="Receiving logs from the running game"
          />
        )}

        <div className="flex-1" />

        <div className="flex items-center gap-0.5">
          {LOG_LEVELS.map((level) => (
            <LevelFilterButton key={level} level={level} count={counts[level]} />
          ))}
        </div>

        <Button
          variant="ghost"
          size="xs"
          onClick={toggleCollapse}
          aria-pressed={collapse}
          title="Group identical messages into one row"
          className={cn(collapse && 'bg-accent text-accent-foreground')}
        >
          <Layers />
          Collapse
        </Button>

        <Button variant="ghost" size="xs" onClick={clear} title="Clear the console">
          <Trash2 />
        </Button>
      </div>

      {open && <ConsoleBody />}
    </div>
  )
}

export default ConsolePanel
