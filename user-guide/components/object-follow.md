# ObjectFollow

Moves an object towards another object continuously. Useful for creating enemies or other objects that follow a target.

## Attributes

![The ObjectFollow card, showing speed, the target id and a stop distance](../images/card-object-follow.png)

| Attribute | Description |
| --- | --- |
| **Speed** | How fast the object moves towards its target. |
| **ObjectID** | ID of the object to follow. |
| **StopDistance** | Distance at which the object stops moving towards its target. |

## Configuring it

The **target is identified by its ID**, not its name, because **multiple objects can have the same name.**
- Select the object you want to follow.
- Copy its ID from the top of the Attributes panel.
- Select the follower and paste the ID into `ObjectID`.

Refer [Editor Docs](../editor.md) to see how to fetch the 
ID of the object

Set `StopDistance` to a suitable value to prevent the follower from continuously overshooting its target.


## Requirements

- **Required:** **[`Transform`](./transform.md) on both objects**. The follower needs its own position to move from and the target's position to move towards.

## In practice

### An enemy that chases the player

Set ObjectID to the player's ID and choose a Speed lower than the player's movement speed to make the chase escapable.

Set StopDistance to roughly the enemy's size to prevent it from moving directly on top of the player.

Pair it with [OnCollisionDamage](./on-collision-damage.md) to make catching the player deal damage.