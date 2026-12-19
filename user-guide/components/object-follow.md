# ObjectFollow

Moves the object towards another one, continuously, with no input. This is the simplest way to make something chase the player.

## Attributes

![The ObjectFollow card, showing speed, the target id and a stop distance](../images/card-object-follow.png)

`SPEED` is how fast it closes the distance, `OBJECTID` is the object to follow, and `STOPDISTANCE` is how close it gets before stopping.

## Configuring it

The target is given by **id**, not by name, because names are not unique.

1. Select the object you want followed.
2. Copy its **ID** from the top of the Attributes panel.
3. Select the follower and paste the id into `objectID`.

Set `stopDistance` to something a little larger than nothing. A follower with no stop distance sits on top of its target and jitters as it overshoots.

## Requirements

- **Required:** `Transform` on **both objects**. The follower needs its own position to move from, and the target's to move towards.
- **Optional:** `Collider`, so obstacles can block the chase.

## In practice

**An enemy that chases the player**

Point `objectID` at the player, set `Speed` below the player's own speed so the chase stays winnable, and set `stopDistance` to roughly the enemy's own size.

Pair it with [OnCollisionDamage](./on-collision-damage.md) so that catching the player actually costs something.

> A follower that is faster than the player is impossible to escape. Keep its speed lower unless that is the point.

---

Back to [all components](./README.md).
