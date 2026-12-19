import { describe, expect, it } from 'vitest'
import {
  countsByLevel,
  formatLogTime,
  levelOf,
  visibleRows,
  type LevelFilter,
  type LogEntry
} from './consoleLogs'

let nextSeq = 0
function entry(partial: Partial<LogEntry> = {}): LogEntry {
  nextSeq += 1
  return {
    seq: nextSeq,
    level: 'info',
    timestamp: '2026-12-19T10:00:00.000Z',
    message: 'something happened',
    ...partial
  }
}

const ALL: LevelFilter = { info: true, warn: true, error: true }

describe('levelOf', () => {
  it('passes through the levels the console draws', () => {
    expect(levelOf(entry({ level: 'warn' }))).toBe('warn')
    expect(levelOf(entry({ level: 'error' }))).toBe('error')
  })

  // the builder can log at debug, and a level we do not draw should still show
  it('treats anything else as info', () => {
    expect(levelOf(entry({ level: 'debug' }))).toBe('info')
    expect(levelOf(entry({ level: '' }))).toBe('info')
  })
})

describe('countsByLevel', () => {
  it('counts each level', () => {
    const counts = countsByLevel([
      entry({ level: 'info' }),
      entry({ level: 'warn' }),
      entry({ level: 'warn' }),
      entry({ level: 'error' })
    ])
    expect(counts).toEqual({ info: 1, warn: 2, error: 1 })
  })

  it('is all zeroes for an empty console', () => {
    expect(countsByLevel([])).toEqual({ info: 0, warn: 0, error: 0 })
  })
})

describe('visibleRows', () => {
  it('keeps one row per entry when not collapsing', () => {
    const entries = [entry({ message: 'a' }), entry({ message: 'a' }), entry({ message: 'b' })]
    const rows = visibleRows(entries, ALL, false)
    expect(rows.map((row) => row.entry.message)).toEqual(['a', 'a', 'b'])
    expect(rows.every((row) => row.count === 1)).toBe(true)
  })

  // the point of collapsing: a per-frame warning should not bury everything
  it('groups identical messages and counts them', () => {
    const entries = [
      entry({ message: 'no Transform' }),
      entry({ message: 'no Transform' }),
      entry({ message: 'no Transform' })
    ]
    const rows = visibleRows(entries, ALL, true)
    expect(rows).toHaveLength(1)
    expect(rows[0].count).toBe(3)
  })

  it('shows the newest entry of a group', () => {
    const first = entry({ message: 'repeated', timestamp: '2026-12-19T10:00:00.000Z' })
    const latest = entry({ message: 'repeated', timestamp: '2026-12-19T10:00:09.000Z' })
    const rows = visibleRows([first, latest], ALL, true)
    expect(rows[0].entry.seq).toBe(latest.seq)
  })

  // The console follows its own bottom, so a message repeating now has to
  // reappear there rather than ticking a counter further up the list.
  it('moves a repeated group to where it last happened', () => {
    const entries = [
      entry({ message: 'first' }),
      entry({ message: 'second' }),
      entry({ message: 'first' })
    ]
    const rows = visibleRows(entries, ALL, true)
    expect(rows.map((row) => row.entry.message)).toEqual(['second', 'first'])
    expect(rows[1].count).toBe(2)
  })

  it('keeps a key pressed and released apart, and surfaces each repeat', () => {
    const press = (key: string): LogEntry => entry({ message: `${key} key pressed` })
    const release = (key: string): LogEntry => entry({ message: `${key} key released` })
    const rows = visibleRows(
      [press('KEY_A'), release('KEY_A'), press('KEY_W'), press('KEY_A')],
      ALL,
      true
    )
    expect(rows.map((row) => `${row.entry.message} x${row.count}`)).toEqual([
      'KEY_A key released x1',
      'KEY_W key pressed x1',
      'KEY_A key pressed x2'
    ])
  })

  it('leaves order alone when a group does not repeat', () => {
    const entries = [entry({ message: 'a' }), entry({ message: 'b' }), entry({ message: 'c' })]
    expect(visibleRows(entries, ALL, true).map((row) => row.entry.message)).toEqual(['a', 'b', 'c'])
  })

  // which object a message is about is the useful half of it
  it('keeps the same message about different objects apart', () => {
    const entries = [
      entry({ message: 'no Transform', gameobjectId: 'a' }),
      entry({ message: 'no Transform', gameobjectId: 'b' })
    ]
    expect(visibleRows(entries, ALL, true)).toHaveLength(2)
  })

  it('keeps the same message at different levels apart', () => {
    const entries = [
      entry({ message: 'same words', level: 'warn' }),
      entry({ message: 'same words', level: 'error' })
    ]
    expect(visibleRows(entries, ALL, true)).toHaveLength(2)
  })

  it('keeps the same message about different components apart', () => {
    const entries = [
      entry({ message: 'missing', gameobjectId: 'a', componentName: 'Transform' }),
      entry({ message: 'missing', gameobjectId: 'a', componentName: 'Collider' })
    ]
    expect(visibleRows(entries, ALL, true)).toHaveLength(2)
  })

  it('drops levels that are filtered out', () => {
    const entries = [entry({ level: 'info' }), entry({ level: 'warn' }), entry({ level: 'error' })]
    const rows = visibleRows(entries, { info: false, warn: false, error: true }, false)
    expect(rows).toHaveLength(1)
    expect(rows[0].entry.level).toBe('error')
  })

  it('counts only what passes the filter', () => {
    const entries = [
      entry({ message: 'x', level: 'warn' }),
      entry({ message: 'x', level: 'warn' }),
      entry({ message: 'x', level: 'info' })
    ]
    const rows = visibleRows(entries, { info: false, warn: true, error: true }, true)
    expect(rows).toHaveLength(1)
    expect(rows[0].count).toBe(2)
  })

  it('is empty for an empty console', () => {
    expect(visibleRows([], ALL, true)).toEqual([])
  })
})

describe('formatLogTime', () => {
  it('reads as a clock with milliseconds', () => {
    expect(formatLogTime('2026-12-19T10:05:09.042Z')).toMatch(/^\d{2}:\d{2}:\d{2}\.\d{3}$/)
  })

  it('is blank rather than Invalid Date for something unparseable', () => {
    expect(formatLogTime('not a timestamp')).toBe('')
  })
})
