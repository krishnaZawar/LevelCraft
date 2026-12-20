# Collider

Allows an object to collide with other objects instead of passing through them.

## Attributes

![The Collider card on a wall, with Immovable ticked](../images/card-collider.png)

| Attribute | Description |
| --- | --- |
| **Immovable** | Prevents the object from being moved by collisions. |

## Configuring it

Enable `Immovable` for objects that should stay in place, such as walls, floors and platforms.
- **Both objects need a Collider to collide.**

The collider's shape and position come from the object's Transform, so no additional sizing is needed.

## Requirements

- **Required:** [`Transform`](./transform.md). Determines the collider's shape and position.

## In practice

### A player standing on a platform

Add a `Collider` to both the player and the platform. Enable Immovable on the platform.

When the player reaches the platform, the collision prevents it from passing through, while the platform stays in place.
