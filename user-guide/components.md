# Components

Components are what an object can do. An object carries a set of them, and that
set is the object's behaviour.

Add one from **Add component** at the bottom of the Attributes panel. Remove
one with the bin icon on its card.

## The set today

| Component | What it gives an object | Needs |
| --- | --- | --- |
| [Transform](#transform) | a place and a size in the world | nothing |
| [Color](#color) | something to see | Transform |
| [InputMovement](#inputmovement) | movement from the keyboard | Transform |
| [ObjectFollow](#objectfollow) | movement towards another object | Transform |
| [Collider](#collider) | a body that collides | Transform |
| [Health](#health) | an amount of damage it can take | nothing |
| [OnCollisionDestroy](#oncollisiondestroy) | destroys what it touches | Collider |
| [OnCollisionDamage](#oncollisiondamage) | hurts what it touches | Collider |

## About dependencies

A **hard dependency** is a component without which this one cannot do its job
at all. The engine will not be able to run it, and it will quietly do nothing.

A **soft dependency** is a component that makes this one more useful but is not
required. `InputMovement` works perfectly without a `Collider`; the object just
walks through walls.

Each component below lists both.

---

## Transform

Where the object is and how big it is. The foundation: an object without a
Transform has no position, so **nothing draws it and nothing can move it**.

| Attribute | Meaning |
| --- | --- |
| `X`, `Y` | position of the top left corner, in world units |
| `W`, `H` | width and height |

Dragging and resizing on the canvas edits these, so you rarely type them by
hand. Typing is for when you want an exact value.

- **Hard dependencies:** none
- **Soft dependencies:** none

> Nearly every other component needs this one. If an object is not showing up
> on the canvas, this is almost always why.

---

## Color

The colour the object is drawn in.

| Attribute | Meaning |
| --- | --- |
| `R`, `G`, `B` | colour channels, 0 to 255 |
| `A` | opacity, 0 is invisible and 255 is solid |

- **Hard dependencies:** `Transform`. There is nowhere to draw a colour without
  a position and a size, so an object with a Color and no Transform is not
  drawn at all.
- **Soft dependencies:** none

---

## InputMovement

Moves the object while the keys you choose are held.

| Attribute | Meaning |
| --- | --- |
| `Speed` | how fast it moves, in world units per second |
| `Move horizontally` | enables movement on the X axis |
| `Left`, `Right` | the keys for that axis, shown once it is enabled |
| `Move vertically` | enables movement on the Y axis |
| `Up`, `Down` | the keys for that axis |

Enabling an axis fills its keys with sensible defaults, `A`/`D` and `W`/`S`,
which you can change. Turning an axis off clears its keys, which is why they
disappear from the card.

Speed may be negative, which inverts the direction a key moves in.

- **Hard dependencies:** `Transform`. Movement is a change of position, and
  without a Transform there is no position to change.
- **Soft dependencies:** `Collider`, so the object is stopped by things rather
  than passing through them. Movement itself works without it.

---

## ObjectFollow

Moves the object towards another object, continuously, with no input.

| Attribute | Meaning |
| --- | --- |
| `Speed` | how fast it closes the distance |
| `objectID` | the id of the object to follow |
| `stopDistance` | how close it gets before stopping |

The target is given by **id**, not by name, because names are not unique.
Select the object you want followed, copy the **ID** shown at the top of its
Attributes panel, and paste it here.

A stop distance keeps the follower from sitting exactly on its target and
jittering as it overshoots and corrects.

- **Hard dependencies:** `Transform` on **both** this object and the one it
  follows. It needs its own position to move from and the target's to move
  towards.
- **Soft dependencies:** `Collider`, so the chase is blocked by obstacles.

---

## Collider

Gives the object a body, so it collides with other bodies.

| Attribute | Meaning |
| --- | --- |
| `Immovable` | the object holds its ground, and the other one is moved instead |

Use `Immovable` for walls, floors and anything that should not be shoved. Leave
it off for things that should be pushed around.

Collision needs **two** colliders. One object with a Collider collides with
nothing. Two immovable objects are left alone, since neither can give way.

- **Hard dependencies:** `Transform`. The body's shape and position are the
  Transform's.
- **Soft dependencies:** none, though it is only interesting alongside
  something that moves, or alongside `OnCollisionDestroy` or
  `OnCollisionDamage`.

---

## Health

How much damage an object can take.

| Attribute | Meaning |
| --- | --- |
| `Health` | the amount remaining, which must be positive |

On its own Health does nothing: it is a number nothing reads. It becomes
meaningful when something damages it.

- **Hard dependencies:** none
- **Soft dependencies:** an `OnCollisionDamage` on some other object, otherwise
  nothing will ever reduce it

---

## OnCollisionDestroy

Destroys the objects it collides with, by group.

| Attribute | Meaning |
| --- | --- |
| `Groups destroyed` | a list of groups whose objects this one destroys on contact |

Add a group with **Add group** and pick from the groups your scene uses.
Remove one with the cross beside it.

This destroys **the other** object, not this one. A bullet that should vanish
on impact needs the thing it hits to carry the rule, or needs to be in a group
the target destroys.

- **Hard dependencies:** `Collider`, on this object and on the one being
  destroyed. Without colliders there is no collision to react to, and the rule
  never fires.
- **Soft dependencies:** none

---

## OnCollisionDamage

Reduces the health of the objects it collides with, by group.

Each rule is a block, and an object can have several.

| Attribute | Meaning |
| --- | --- |
| `Group` | whose objects this rule damages |
| `Damage` | how much health each hit takes, must be at least 1 |
| `Cooldown (ms)` | how long before this rule can hit the same target again |

Cooldown is what stops an object resting against another from draining it
instantly, since the two touch on every frame.

Add a rule with **Add rule** and remove one with the cross on its block. One
rule per group.

- **Hard dependencies:** `Collider` on this object and the target, and
  **`Health` on the target**. Damage with nothing to reduce does nothing.
- **Soft dependencies:** none

---

## Component lifecycle

**Added.** The component appears with sensible defaults and is live
immediately. Nothing needs applying.

**Edited.** Values commit as you make them: a number on blur or Enter, a
checkbox and a dropdown at once. Values are clamped to what the component
accepts rather than rejected.

**During a run.** Components do their work each frame: movement components
produce movement, the engine resolves collisions, collision rules fire. State
that changes during a run, such as health, is discarded when the run stops.

**Removed.** The bin icon removes the component and its values. Removing one
that others depend on does not remove them, it just stops them working, which
is worth remembering when something suddenly does nothing.

## Worked examples

### A player that walks into walls

| Object | Group | Components |
| --- | --- | --- |
| Player | `player` | Transform, Color, InputMovement, Collider |
| Wall | `walls` | Transform, Color, Collider (Immovable) |

The wall is immovable so the player stops against it instead of pushing it.

### An enemy that chases and hurts

| Object | Group | Components |
| --- | --- | --- |
| Player | `player` | Transform, Color, Collider, InputMovement, **Health** |
| Enemy | `enemies` | Transform, Color, Collider, ObjectFollow, **OnCollisionDamage** |

Point the enemy's `ObjectFollow` at the player, and give its
`OnCollisionDamage` a rule for the `player` group: damage `10`, cooldown
`1000`, so it hurts once a second while touching.

Without `Health` on the player, the damage rule fires and does nothing.

### Coins that disappear when collected

| Object | Group | Components |
| --- | --- | --- |
| Player | `player` | Transform, Color, Collider, InputMovement, **OnCollisionDestroy** |
| Coin | `coins` | Transform, Color, Collider |

Set the player's `Groups destroyed` to `coins`. Every coin in that group
disappears on contact, including ones you add later.
