import { describe, expect, it } from 'vitest'
import type { GameState } from '../api/gameApi'
import { componentNamesInOrder, syncComponentOrder } from './order'

function objectWith(id: string, components: string[]): GameState[string] {
  return {
    id,
    name: id,
    group: 'group',
    components: Object.fromEntries(components.map((name) => [name, {}]))
  }
}

function state(objects: Record<string, string[]>): GameState {
  return Object.fromEntries(
    Object.entries(objects).map(([id, components]) => [id, objectWith(id, components)])
  )
}

describe('componentNamesInOrder', () => {
  it('falls back to what is attached when nothing is pinned yet', () => {
    expect(componentNamesInOrder(undefined, ['Transform', 'Color'])).toEqual(['Transform', 'Color'])
  })

  it('keeps the pinned order', () => {
    expect(componentNamesInOrder(['Color', 'Transform'], ['Transform', 'Color'])).toEqual([
      'Color',
      'Transform'
    ])
  })

  it('appends something newly attached', () => {
    expect(componentNamesInOrder(['Color'], ['Color', 'Health'])).toEqual(['Color', 'Health'])
  })

  it('drops something no longer attached', () => {
    expect(componentNamesInOrder(['Color', 'Health'], ['Color'])).toEqual(['Color'])
  })
})

describe('syncComponentOrder', () => {
  // The bug this guards: editor/backend builds its component list from a map,
  // and ranging over a Go map is randomised, so the same object can arrive
  // with its components in a different rotation after any edit.
  it('holds the first order it saw when the response comes back rotated', () => {
    const first = state({ player: ['Transform', 'Color', 'Collider'] })
    const pinned = syncComponentOrder({}, first)
    expect(pinned.player).toEqual(['Transform', 'Color', 'Collider'])

    const rotated = state({ player: ['Collider', 'Transform', 'Color'] })
    expect(syncComponentOrder(pinned, rotated).player).toEqual(['Transform', 'Color', 'Collider'])
  })

  it('stays put across many rotated responses', () => {
    let order = syncComponentOrder({}, state({ player: ['Transform', 'Color', 'Collider'] }))
    const rotations = [
      ['Color', 'Collider', 'Transform'],
      ['Collider', 'Transform', 'Color'],
      ['Transform', 'Color', 'Collider']
    ]
    for (const rotation of rotations) {
      order = syncComponentOrder(order, state({ player: rotation }))
      expect(order.player).toEqual(['Transform', 'Color', 'Collider'])
    }
  })

  it('respects an order the user set by dragging', () => {
    const dragged = { player: ['Collider', 'Transform', 'Color'] }
    const next = syncComponentOrder(dragged, state({ player: ['Transform', 'Color', 'Collider'] }))
    expect(next.player).toEqual(['Collider', 'Transform', 'Color'])
  })

  it('puts a newly added component at the end', () => {
    const pinned = { player: ['Transform', 'Color'] }
    const next = syncComponentOrder(pinned, state({ player: ['Health', 'Transform', 'Color'] }))
    expect(next.player).toEqual(['Transform', 'Color', 'Health'])
  })

  it('forgets a removed component', () => {
    const pinned = { player: ['Transform', 'Color', 'Health'] }
    const next = syncComponentOrder(pinned, state({ player: ['Color', 'Transform'] }))
    expect(next.player).toEqual(['Transform', 'Color'])
  })

  it('pins each object separately', () => {
    const next = syncComponentOrder(
      { player: ['Color', 'Transform'] },
      state({ player: ['Transform', 'Color'], wall: ['Transform', 'Collider'] })
    )
    expect(next.player).toEqual(['Color', 'Transform'])
    expect(next.wall).toEqual(['Transform', 'Collider'])
  })

  // Otherwise the map grows for the life of the session.
  it('drops objects that are gone', () => {
    const next = syncComponentOrder(
      { player: ['Transform'], deleted: ['Transform'] },
      state({ player: ['Transform'] })
    )
    expect(Object.keys(next)).toEqual(['player'])
  })

  it('copes with an object carrying no components', () => {
    expect(syncComponentOrder({}, state({ fresh: [] })).fresh).toEqual([])
  })
})
