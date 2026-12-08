import { describe, expect, it } from 'vitest'
import { cardConfig, getCardConfig, resolveRows } from './config'

// Importing the module at all parses and validates the real shipped config, so
// a broken component-cards.yaml fails here rather than in front of a user.
describe('the shipped config', () => {
  // Asserting the exact set would fail every time a component is added, which
  // says nothing about whether the config is correct. What matters is that
  // every card it declares is actually laid out.
  it('gives every component it declares at least one row', () => {
    const components = Object.entries(cardConfig.components)

    expect(components.length).toBeGreaterThan(0)
    for (const [name, card] of components) {
      expect(card.rows.length, `${name} declares no rows`).toBeGreaterThan(0)
    }
  })

  it('gates the movement keys behind their axis', () => {
    const rows = getCardConfig('InputMovement')?.rows ?? []
    const keyRow = rows.find((row) => row.fields.some((field) => field.field === 'leftKey'))
    expect(keyRow?.visibleIf).toEqual({ field: 'allowX', equals: true })
  })

  // The engine rejects an axis switched on without its keys, so the checkbox
  // has to carry them.
  it('names default keys on the axis checkboxes', () => {
    const rows = getCardConfig('InputMovement')?.rows ?? []
    const allowX = rows.flatMap((row) => row.fields).find((field) => field.field === 'allowX')
    expect(allowX?.enables).toEqual({ leftKey: 'KEY_A', rightKey: 'KEY_D' })
  })
})

describe('resolveRows', () => {
  it('lays out a configured component the way the config says', () => {
    const { rows } = resolveRows('Transform', { x: 1, y: 2, w: 3, h: 4 })
    expect(rows.map((row) => row.fields.map((field) => field.field))).toEqual([
      ['x', 'y'],
      ['w', 'h']
    ])
  })

  // A component nobody has laid out yet still has to be editable, or adding
  // one to the engine would make it invisible in the editor.
  it('falls back to the fields a component actually carries', () => {
    const { rows } = resolveRows('NotConfigured', { speed: 10, enabled: true, tag: 'hero' })
    expect(rows.map((row) => row.fields[0])).toEqual([
      expect.objectContaining({ field: 'speed', input: 'number' }),
      expect.objectContaining({ field: 'enabled', input: 'checkbox' }),
      expect.objectContaining({ field: 'tag', input: 'text' })
    ])
  })

  // Adding a field in Go should never make it invisible — just unstyled until
  // someone lays it out.
  it('appends fields the config does not mention', () => {
    const { rows } = resolveRows('Transform', { x: 1, y: 2, w: 3, h: 4, rotation: 90 })
    const laidOut = rows.flatMap((row) => row.fields.map((field) => field.field))
    expect(laidOut).toEqual(['x', 'y', 'w', 'h', 'rotation'])
  })

  it('does not invent rows for fields the component is missing', () => {
    const { rows } = resolveRows('Transform', { x: 1, y: 2, w: 3, h: 4 })
    expect(rows).toHaveLength(2)
  })
})

describe('the new collision cards', () => {
  // The engine rejects a damage or cooldown of zero, so an entry has to be
  // valid the moment it is added or it can never be saved.
  it('starts a damage rule at values the engine accepts', () => {
    const rows = getCardConfig('OnCollisionDamage')?.rows ?? []
    const item = rows[0].fields[0].item
    const byName = Object.fromEntries((item?.fields ?? []).map((field) => [field.field, field]))

    expect(byName.damage.default).toBeGreaterThan(0)
    expect(byName.coolDownMs.default).toBeGreaterThan(0)
  })

  it('picks groups from the scene rather than restating them', () => {
    const destroy = getCardConfig('OnCollisionDestroy')?.rows[0].fields[0]
    expect(destroy?.item?.optionsFrom).toBe('groups')
  })
})
