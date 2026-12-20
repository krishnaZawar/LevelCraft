# OnCollisionDamage

Damages objects when they collide with this object, based on their group.

## Attributes

![The OnCollisionDamage card, with one rule targeting the player group](../images/card-on-collision-damage.png)

Each rule contains three attributes:

| Attribute | Description |
| --- | --- |
| **Group** | Group of objects to damage. |
| **Damage** | Amount of health removed per hit. |
| **Cooldown (MS)** | Time between consecutive hits on the same target, in milliseconds. |

## Configuring it

Use **Add Rule** to add a new damage rule and the cross button to remove one.
- Each rule must target a **different group**. Duplicate groups are not allowed.
- `Damage` and `Cooldown` must both be greater than zero.
- Cooldown prevents objects in contact from taking damage continuously every frame.

You can add multiple rules to damage different groups with different amounts. For example, an object could deal 10 damage to the player group and 1 damage to the pets group.

## Requirements

- **Required:** **[`Collider`](./collider.md) on both this object and the target**. Required for collision detection.
- **Required:**  **[`Health`](./health.md) on the target**. Determines how much damage the target can take.

## In practice

### A spike that hurts the player

Add `Collider` and `OnCollisionDamage` to the spike, and `Collider` and `Health` to the player.

Configure a rule targeting the player group with Damage set to 10 and Cooldown set to 1000.

The player takes 10 damage once per second while remaining in contact with the spike.