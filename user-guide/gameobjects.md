# Gameobjects

Everything in your game is a gameobject: the player, an enemy, a wall, a pickup, the floor.

## What one is

| | |
| --- | --- |
| **id** | assigned once, never changes, how other objects refer to it |
| **name** | for you, so the hierarchy reads well |
| **group** | a label shared with other objects, how components refer to a set of them |
| **components** | everything the object can do |

That is all of it. There is no player type or enemy type in LevelCraft. An object is a player because it carries `InputMovement`, and an enemy because it carries `OnCollisionDamage`.

> A new object has **no components at all**. It exists, but with no position and nothing to draw, so it stays invisible until you add a `Transform`.

## Composing one

Ask what it needs to do, then add the components that do it.

- **A wall:** `Transform` + `Color` + `Collider` (immovable)
- **A player:** `Transform` + `Color` + `Collider` + `InputMovement` + `Health`
- **A chasing enemy:** `Transform` + `Color` + `Collider` + `ObjectFollow` + `OnCollisionDamage`

Notice how much they share. The difference between scenery, a player and an enemy is two or three components, not three different kinds of thing.

## Groups

A group is a label. Several objects can share one.

Groups are how components talk about other objects. `OnCollisionDestroy` does not name what it destroys, it names a **group**, so one rule covers every bullet in the scene and keeps working as you add more.

```text
Player        group: player
Bullet 1      group: bullets   ┐
Bullet 2      group: bullets   ├─ one rule covers all three
Bullet 3      group: bullets   ┘
```

- **Choose group names early.** They are the only way one object refers to many.
- **A rule pointing at an unused group never fires**, and nothing warns you.
- The default group is `Group`, which is a placeholder worth changing.

## Lifecycle

**While editing**

```text
Add Object ──► exists, no components
     ├── add components, set values     applies immediately
     ├── drag or resize on canvas       edits its Transform
     ├── Duplicate                      a full copy, named Player (1)
     ├── Save                           written to scene.json
     └── Delete                         gone
```

There is no apply step. A value is live the moment you commit it; **Save** is what makes it permanent.

**While running**

```text
Run ──► the scene is loaded into the engine
          each frame: components produce events, the engine applies them
Stop ──► the run is discarded
```

**A run never changes your project.** Objects destroyed, health lost, positions moved: none of it is written back. That is what makes a run safe to use for trying things.

An object destroyed by `OnCollisionDestroy` is gone for the rest of that run and back on the next one.

## Example: coins and spikes

| Object | Group | Components |
| --- | --- | --- |
| Player | `player` | Transform, Color, Collider, InputMovement, Health, OnCollisionDestroy |
| Coin | `coins` | Transform, Color, Collider |
| Spike | `hazards` | Transform, Color, Collider, OnCollisionDamage |

- Set the player's **Groups destroyed** to `coins`, so touching a coin removes it.
- Give each spike an **OnCollisionDamage** rule targeting `player`, so the hazard does the damaging rather than the player damaging itself.
- Add more coins and spikes by duplicating. They keep their groups, so the rules keep working untouched.

Next: [Components](./components.md), for what each one does and what it needs.
