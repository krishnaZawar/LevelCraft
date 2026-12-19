# Collider

Gives the object a body, so it collides with other bodies instead of passing through them.

A `Collider` is also what makes the collision components work. [OnCollisionDestroy](./on-collision-destroy.md) and [OnCollisionDamage](./on-collision-damage.md) both need one to have anything to react to.

## Attributes

![The Collider card on a wall, with Immovable ticked](../images/card-collider.png)

A single tick box. **Immovable** means the object holds its ground and the other one is moved instead.

## Configuring it

The body's shape and position come from the object's `Transform`, so there is nothing to size here.

Tick **Immovable** for anything that should not be shoved: walls, floors, platforms.

- **Collision needs two colliders.** One object with a `Collider` collides with nothing.
- **Two immovable objects are left alone**, because neither can give way.

## Requirements

- **Required:** `Transform`. The body's shape and position are the Transform's.
- **Optional:** none, though a collider only becomes interesting next to something that moves, destroys or damages.

## In practice

| Object | Immovable | Why |
| --- | --- | --- |
| Player | No | It has to be stopped by things |
| Wall | Yes | It should stop the player, not slide away |
| Coin | No | It is picked up rather than pushed |

> If a player pushes a wall across the screen, the wall is missing its **Immovable** tick.

---

Back to [all components](./README.md).
