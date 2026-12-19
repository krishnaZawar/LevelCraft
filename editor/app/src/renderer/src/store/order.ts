import type { GameState } from '../api/gameApi'

// Keeps the Hierarchy's manual drag-reorder in sync with whatever ids
// actually exist right now — editor/backend has no persisted order field,
// so this is session-only and just needs to never go stale after an
// add/delete/reload: drop ids that no longer exist, append any new ones.
export function syncOrder(order: string[], gameObjects: GameState): string[] {
  const ids = new Set(Object.keys(gameObjects))
  const kept = order.filter((id) => ids.has(id))
  const missing = Object.keys(gameObjects).filter((id) => !kept.includes(id))
  return [...kept, ...missing]
}

// Drop-to-reorder, shared by the Hierarchy's objects and the Attributes
// panel's components. Dragging forward drops after the target and backward
// drops before it, so dropping onto the next sibling actually moves.
export function moveWithin(order: string[], draggedId: string, targetId: string): string[] {
  const draggedFrom = order.indexOf(draggedId)
  const targetFrom = order.indexOf(targetId)
  if (draggedFrom === -1 || targetFrom === -1 || draggedId === targetId) return order

  const next = order.filter((id) => id !== draggedId)
  let insertAt = next.indexOf(targetId)
  if (draggedFrom < targetFrom) insertAt += 1
  next.splice(insertAt, 0, draggedId)
  return next
}

// The order components are shown in for one object, so a user can float the
// ones they touch often to the top. Session-only, like the Hierarchy's order:
// the backend stores components in a map and has no order of its own.
export function componentNamesInOrder(order: string[] | undefined, attached: string[]): string[] {
  if (!order) return attached
  const kept = order.filter((name) => attached.includes(name))
  return [...kept, ...attached.filter((name) => !kept.includes(name))]
}

// Pins every object's component order the first time it is seen, so the
// cards keep their places when a value is edited. Without this, an object
// with no explicit order falls back to whatever order the response arrived
// in, and editor/backend builds that list from a map: ranging over one is
// randomised in Go, so each edit could repaint the cards in a new rotation.
// Only reorderComponents changes a pinned order from here on.
export function syncComponentOrder(
  current: Record<string, string[]>,
  gameObjects: GameState
): Record<string, string[]> {
  const next: Record<string, string[]> = {}
  for (const [id, object] of Object.entries(gameObjects)) {
    next[id] = componentNamesInOrder(current[id], Object.keys(object?.components ?? {}))
  }
  return next
}
