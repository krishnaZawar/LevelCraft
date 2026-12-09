# Gameobjects

Everything in your game is a gameobject: the player, an enemy, a wall, a
pickup, the floor.

## What one actually is

A gameobject is almost nothing on its own:

| | |
| --- | --- |
| **id** | assigned once, never changes, how other objects refer to it |
| **name** | for you, so the hierarchy is readable |
| **group** | a label shared with other objects, how components refer to a set of them |
| **components** | everything the object can do |

That is the whole of it. There is no "player type" or "enemy type" in
LevelCraft. An object is a player because it carries `InputMovement`, and an
enemy because it carries `OnCollisionDamage`.

> A brand new object has **no components at all**. It exists, but it has no
> position and nothing to draw, so you will not see it on the canvas until you
> add a `Transform`.

## Composing one

Build an object by asking what it needs to do.

**A wall.** It needs to be somewhere, be visible, and stop things.

```text
Transform  +  Color  +  Collider (immovable)
```

**A player.** Same, but it moves when keys are pressed and can be hurt.

```text
Transform  +  Color  +  Collider  +  InputMovement  +  Health
```

**An enemy that chases and hurts you.**

```text
Transform  +  Color  +  Collider  +  ObjectFollow  +  OnCollisionDamage
```

Notice how much the three share. The difference between scenery, a player and
an enemy is two or three components, not three different kinds of thing.

## Groups

A group is a label on an object. Several objects can share one.

Groups are how components talk about other objects. `OnCollisionDestroy` does
not name the objects it destroys, it names their **group**, so one rule covers
every bullet in the scene and keeps working as you add more.

```text
Player        group: player
Bullet 1      group: bullets     ┐
Bullet 2      group: bullets     ├─ one rule covers all three
Bullet 3      group: bullets     ┘
```

Pick group names before you need them. They are the only way one object refers
to many, and a component pointing at a group nothing uses simply never fires.

The default group on a new object is `Group`, which is a placeholder worth
changing.

## Lifecycle

### While you are editing

```text
Add Object ──► exists, no components
     │
     ├── add components, set values     every edit applies at once
     ├── drag or resize on the canvas   edits its Transform
     ├── Duplicate                      a copy, components and all
     │
     ├── Save      written to scene.json
     └── Delete    gone
```

Editing is immediate. There is no apply step: a value you change is live in the
editor's copy of the scene the moment you commit it. **Save** is what makes it
permanent.

**Duplicate** copies everything, including every component and its values, and
names the copy `Player (1)`, `Player (2)` and so on.

### While the game runs

```text
Run ──► the scene is loaded into the engine
          │
          │   each frame:
          │     components produce events  (movement, collisions)
          │     the engine applies them    (positions, damage, destruction)
          │
Stop ──► the run is discarded
```

The important part: **a run never changes your project**. Objects destroyed
during play, health reduced, positions moved, none of it is written back. Stop
the game and your scene is exactly as you left it.

That is why a run can be used freely to try something.

### An object destroyed during play

`OnCollisionDestroy` removes an object from the running game. It disappears for
the rest of that run and is back the next time you press Run, because the run
started from a copy.

## A worked example

A player that collects coins and is hurt by spikes.

**Coin**, one of several.

| | |
| --- | --- |
| name | `Coin` |
| group | `coins` |
| components | `Transform`, `Color`, `Collider` |

**Spike**, one of several.

| | |
| --- | --- |
| name | `Spike` |
| group | `hazards` |
| components | `Transform`, `Color`, `Collider` |

**Player**.

| | |
| --- | --- |
| name | `Player` |
| group | `player` |
| components | `Transform`, `Color`, `Collider`, `InputMovement`, `Health`, `OnCollisionDestroy` |

Set the player's `OnCollisionDestroy` groups to `coins`, so touching a coin
removes it.

Give each **Spike** an `OnCollisionDamage` rule targeting the `player` group,
so the hazard does the damaging rather than the player damaging itself.

Add more coins and spikes by duplicating. They inherit the groups, so the rules
keep working without being touched.

## Where next

[Components](./components.md) covers every component in detail: its attributes,
what it requires to work, and what it does not.
