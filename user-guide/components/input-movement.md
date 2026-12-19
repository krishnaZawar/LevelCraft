# InputMovement

Moves the object while the keys you choose are held. This is what turns an object into something the player steers.

## Attributes

![The InputMovement card, with both axes on and their keys set](../images/card-input-movement.png)

`Speed` is in world units per second. Each axis has a tick box that turns it on, and its two key pickers only appear once it is on.

## Configuring it

Tick an axis to turn it on, and its two key pickers appear already filled with `A`/`D` or `W`/`S`. Change them to whatever suits your game.

- Turning an axis off clears its keys, which is why they disappear from the card.
- Leave an axis off to constrain movement. A paddle that only slides sideways has horizontal on and vertical off.
- `Speed` may be negative, which inverts the direction each key moves in.

## Requirements

- **Required:** `Transform`. Movement is a change of position, and there is no position without it.
- **Optional:** `Collider`, so that walls and other bodies stop the object instead of being walked through.

## In practice

**A character you steer in any direction**

Both axes on, speed around `200`. The default `W` `A` `S` `D` needs no changing.

**A paddle**

Horizontal on, vertical off. The paddle slides along one line however hard the player tries otherwise.

> Movement with no `Collider` passes through everything. Add one to both the player and the wall when you want the wall to stop it.

---

Back to [all components](./README.md).
