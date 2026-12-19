# OnCollisionDamage

Reduces the health of objects this one touches, chosen by group. One rule per group, and an object can carry several.

## Attributes

![The OnCollisionDamage card, with one rule targeting the player group](../images/card-on-collision-damage.png)

Each rule is a block of three settings: the `GROUP` it damages, the `DAMAGE` taken per hit, and the `COOLDOWN (MS)` before that rule can hit the same target again.

## Configuring it

**Add rule** adds a block, and the cross on a block removes it.

- Each rule targets a **different** group. The same group twice is rejected.
- `Damage` and `Cooldown` both have to be above zero.
- Cooldown is what stops two objects resting against each other from draining health every frame. Without a sensible one, contact is instantly fatal.

Several rules on one object let it hurt different things by different amounts, for example `player` for 10 and `pets` for 1.

## Requirements

- **Required:** `Collider` on **this object and on the target**, or there is no collision to react to.
- **Required:** [`Health`](./health.md) on **the target**. Damage with nothing to reduce does nothing at all.
- **Optional:** none.

## In practice

**A spike that hurts the player**

| Object | Group | Carries |
| --- | --- | --- |
| Player | `player` | `Collider`, `Health` |
| Spike | `hazards` | `Collider`, `OnCollisionDamage` targeting `player` |

Damage `10` with a cooldown of `1000` costs the player ten health a second while they stand on it.

**An enemy that chases and hurts**

Add [ObjectFollow](./object-follow.md) to the same enemy, pointed at the player, and the two components together make something that pursues and punishes.

> The most common reason nothing happens is `Health` missing on the target. The rule fires correctly and has nothing to reduce.

---

Back to [all components](./README.md).
