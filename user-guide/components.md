# Components

Components are what an object can do. The set it carries is its behaviour.

Add one from **Add component** at the bottom of the Attributes panel. Remove one with the bin icon on its card.

| Component | Gives an object | Needs |
| --- | --- | --- |
| [Transform](#transform) | a place and a size | nothing |
| [Color](#color) | something to see | Transform |
| [InputMovement](#inputmovement) | movement from the keyboard | Transform |
| [ObjectFollow](#objectfollow) | movement towards another object | Transform |
| [Collider](#collider) | a body that collides | Transform |
| [Health](#health) | damage it can take | nothing |
| [OnCollisionDestroy](#oncollisiondestroy) | destroys what it touches | Collider |
| [OnCollisionDamage](#oncollisiondamage) | hurts what it touches | Collider |

## Reading the dependencies

- **Hard:** without it, this component cannot do its job at all. It fails quietly rather than complaining.
- **Soft:** makes it more useful, but is not required. `InputMovement` works fine without a `Collider`; the object just walks through walls.

---

## Transform

Where the object is and how big. An object without one has no position, so **nothing draws it and nothing can move it**.

| Attribute | Meaning |
| --- | --- |
| `X`, `Y` | position of the top left corner |
| `W`, `H` | width and height |

Dragging and resizing on the canvas edit these. Type them when you want an exact value.

- **Hard:** none
- **Soft:** none

> Nearly every other component needs this one. An object missing from the canvas is almost always missing a Transform.

---

## Color

The colour the object is drawn in.

| Attribute | Meaning |
| --- | --- |
| `R`, `G`, `B` | channels, 0 to 255 |
| `A` | opacity, 0 invisible to 255 solid |

- **Hard:** `Transform`. A colour with no position or size has nowhere to be drawn, so the object is skipped entirely.
- **Soft:** none

---

## InputMovement

Moves the object while the keys you choose are held.

| Attribute | Meaning |
| --- | --- |
| `Speed` | world units per second |
| `Move horizontally` | enables the X axis |
| `Left`, `Right` | that axis's keys, shown once it is on |
| `Move vertically` | enables the Y axis |
| `Up`, `Down` | that axis's keys |

- Enabling an axis fills its keys with `A`/`D` and `W`/`S`. Change them freely.
- Turning an axis off clears its keys, which is why they vanish from the card.
- Speed may be negative, which inverts the direction each key moves in.

**Dependencies**

- **Hard:** `Transform`. Movement is a change of position, and there is none without it.
- **Soft:** `Collider`, so things stop it instead of being walked through.

---

## ObjectFollow

Moves the object towards another one, continuously, with no input.

| Attribute | Meaning |
| --- | --- |
| `Speed` | how fast it closes the distance |
| `objectID` | the id of the object to follow |
| `stopDistance` | how close it gets before stopping |

- The target is given by **id**, not name, because names are not unique. Select the target, copy the **ID** from the top of its Attributes panel, and paste it here.
- A stop distance keeps the follower from sitting on its target and jittering as it overshoots.

**Dependencies**

- **Hard:** `Transform` on **both** objects. It needs its own position to move from and the target's to move towards.
- **Soft:** `Collider`, so obstacles block the chase.

---

## Collider

Gives the object a body, so it collides with other bodies.

| Attribute | Meaning |
| --- | --- |
| `Immovable` | the object holds its ground and the other one is moved instead |

- Use **Immovable** for walls, floors and anything that should not be shoved.
- Collision needs **two** colliders. One object with a Collider collides with nothing.
- Two immovable objects are left alone, since neither can give way.

**Dependencies**

- **Hard:** `Transform`. The body's shape and position are the Transform's.
- **Soft:** none, though it only becomes interesting next to something that moves, destroys or damages.

---

## Health

How much damage an object can take.

| Attribute | Meaning |
| --- | --- |
| `Health` | the amount remaining, must be positive |

On its own this is a number nothing reads. It matters once something damages it.

- **Hard:** none
- **Soft:** an `OnCollisionDamage` somewhere, or nothing will ever reduce it

---

## OnCollisionDestroy

Destroys the objects it collides with, by group.

| Attribute | Meaning |
| --- | --- |
| `Groups destroyed` | groups whose objects this one destroys on contact |

- **Add group** picks from the groups your scene uses. The cross removes one.
- This destroys **the other** object, not this one.

> A bullet that should vanish on impact needs the thing it hits to carry the rule, or needs to be in a group the target destroys.

**Dependencies**

- **Hard:** `Collider` on this object and on the target. No colliders, no collision, and the rule never fires.
- **Soft:** none

---

## OnCollisionDamage

Reduces the health of objects it collides with, by group. One rule per group, and an object can have several.

| Attribute | Meaning |
| --- | --- |
| `Group` | whose objects this rule damages |
| `Damage` | health taken per hit, at least 1 |
| `Cooldown (ms)` | wait before this rule can hit the same target again |

- **Add rule** adds a block, and the cross on a block removes it.
- Cooldown is what stops two objects resting against each other draining health every frame.

**Dependencies**

- **Hard:** `Collider` on both objects, and **`Health` on the target**. Damage with nothing to reduce does nothing.
- **Soft:** none

---

## Component lifecycle

- **Added:** appears with sensible defaults and is live at once. Nothing needs applying.
- **Edited:** numbers commit on blur or `Enter`, checkboxes and dropdowns at once. Values are clamped, not rejected.
- **During a run:** components do their work each frame. State that changes while playing, such as health, is discarded when the run stops.
- **Removed:** the component and its values go. Anything depending on it is left in place but stops working, which is worth remembering when something suddenly does nothing.

## Examples

**A player that walks into walls**

| Object | Group | Components |
| --- | --- | --- |
| Player | `player` | Transform, Color, InputMovement, Collider |
| Wall | `walls` | Transform, Color, Collider (Immovable) |

The wall is immovable, so the player stops against it instead of pushing it.

**An enemy that chases and hurts**

| Object | Group | Components |
| --- | --- | --- |
| Player | `player` | Transform, Color, Collider, InputMovement, **Health** |
| Enemy | `enemies` | Transform, Color, Collider, ObjectFollow, **OnCollisionDamage** |

Point the enemy's `ObjectFollow` at the player's id, and give its damage rule the `player` group with damage `10` and cooldown `1000`, so it hurts once a second on contact.

> Without `Health` on the player, the rule fires and does nothing.

**Coins that disappear when collected**

| Object | Group | Components |
| --- | --- | --- |
| Player | `player` | Transform, Color, Collider, InputMovement, **OnCollisionDestroy** |
| Coin | `coins` | Transform, Color, Collider |

Set the player's **Groups destroyed** to `coins`. Every coin in that group disappears on contact, including ones added later.
