import { describe, expect, it } from 'vitest'
import { isValidProjectName } from './projectApi'

describe('isValidProjectName', () => {
  it('accepts names the backend regex allows', () => {
    expect(isValidProjectName('MyGame')).toBe(true)
    expect(isValidProjectName('play-abc')).toBe(true)
    expect(isValidProjectName('a')).toBe(true)
  })

  it('rejects spaces, leading digits, and empty names', () => {
    expect(isValidProjectName('My Game')).toBe(false)
    expect(isValidProjectName('1game')).toBe(false)
    expect(isValidProjectName('')).toBe(false)
    expect(isValidProjectName('  ')).toBe(false)
  })
})
