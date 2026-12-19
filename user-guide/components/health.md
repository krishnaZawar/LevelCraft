# Health

How much damage an object can take.

On its own this is a number nothing reads. It becomes meaningful once something damages it, which means an [OnCollisionDamage](./on-collision-damage.md) rule somewhere pointing at this object's group.

## Attributes

![The Health card, showing a health value of 100](../images/card-health.png)

One number, the amount remaining. It starts at `100`.

## Configuring it

Set the starting amount. Damage during a run reduces it from there.

Health lost while playing belongs to that run. Stop the game and the object is back to its full amount.

## Requirements

- **Required:** none. `Health` is valid on any object.
- **Optional:** an `OnCollisionDamage` rule somewhere that targets this object's group. Without one, nothing will ever reduce it.

## In practice

Put `Health` on whatever is meant to be hurt, and the damage rule on whatever does the hurting.

| Object | Carries |
| --- | --- |
| Player | `Health`, because it is the thing taking damage |
| Spike | `OnCollisionDamage` targeting `player` |

A common mistake is to put both on the player. The rule then fires against whatever the player touches, rather than hurting the player.

---

Back to [all components](./README.md).
