# OnCollisionDestroy

Destroys objects that collide with this object, based on their group.

## Attributes

![The OnCollisionDestroy card, with one group row set to coins](../images/card-on-collision-destroy.png)

A list of groups whose objects will be destroyed on contact.

## Configuring it

Use Add Group to add a group and the cross button to remove one. Select from the groups already used in your scene.

> The component destroys the other object, not the object carrying it.

For example:
- A player with `OnCollisionDestroy` targeting coins collects coins.
- A coin with `OnCollisionDestroy` targeting player destroys the player instead.

Add the component to whichever object should survive the collision.

## Requirements

- **Required:** **[`Collider`](./collider.md) on both this object and the target**. Required for collision detection.

## In practice

### Collectible coins

Add `OnCollisionDestroy` to the player and configure it to target the coins group.

Add `Collider` to each coin and assign them to the coins group.

When the player touches a coin, the coin is destroyed. Any new objects assigned to the same group will also be collected on contact.