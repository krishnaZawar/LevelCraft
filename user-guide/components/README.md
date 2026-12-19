# Components

Components are what an object can do. The set it carries is its appearance and its behaviour.

## The components

| Component | Gives an object | Requires |
| --- | --- | --- |
| [Transform](./transform.md) | A place and a size | Nothing |
| [Color](./color.md) | Something to see | `Transform` |
| [InputMovement](./input-movement.md) | Movement from the keyboard | `Transform` |
| [ObjectFollow](./object-follow.md) | Movement towards another object | `Transform` on both objects |
| [Collider](./collider.md) | A body that collides | `Transform` |
| [Health](./health.md) | Damage it can take | Nothing |
| [OnCollisionDestroy](./on-collision-destroy.md) | Destroys what it touches | `Collider` on both objects |
| [OnCollisionDamage](./on-collision-damage.md) | Hurts what it touches | `Collider` on both, `Health` on the target |

## Adding and removing

Select an object, then use **Add component** at the bottom of the Attributes panel.

![The Add component list, open on an object with no components yet](../images/add-component.png)

The list only offers what the object does not already have, so it gets shorter as you go. An object cannot carry the same component twice.

Each component you add gets a card.

![A component card, with its drag handle, collapse control, remove button and attributes marked](../images/component-card.png)

1. **Drag the handle** to reorder cards. This is for your convenience and does not change the game.
2. **Collapse** with the chevron, to get long cards out of the way.
3. **Remove the component** with the bin icon.
4. The component's **attributes**, which is what you set.

Edits apply as you make them. Numbers commit when you leave the field or press `Enter`, and `Escape` abandons the edit. Out of range values are clamped rather than rejected.

## Requirements

Most components need something else to be useful. Each component page lists its requirements in two forms.

**Required component.** The component cannot do its job without it. Nothing breaks and nothing warns you: the component simply does nothing. A `Color` on an object with no `Transform` is the clearest case, because the object has nowhere to be drawn, so it is skipped entirely.

**Optional component.** Not needed, but it changes what the behaviour is worth. `InputMovement` works perfectly well with no `Collider`. The object just walks through walls.

Some requirements are on **the other object** rather than this one. A collision needs a `Collider` on both sides, and damage needs `Health` on whatever is being damaged. Those are called out where they apply.

> Nothing in the editor flags an unmet requirement. If a component seems to do nothing, its requirements are the first thing to check.

## Component lifecycle

A component belongs to one gameobject and cannot exist on its own.

| Stage | What happens |
| --- | --- |
| **Added** | Appears with sensible defaults and is live at once |
| **Edited** | Values apply as you commit them. There is no apply step |
| **Instantiated** | When the game runs, the component comes to life with its object |
| **Acting** | Each frame it does its work, and the engine applies the result |
| **Ends** | It stops when its object is destroyed, or when the run stops |
| **Removed** | Removing it in the editor takes its values with it |

A component's life is its object's life. It arrives when the object is instantiated and ends when the object is destroyed.

> State that changes while playing, such as health lost, belongs to the run and is discarded when the run stops.

## Putting components together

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

---

That is every component LevelCraft has today. Between them you have enough to build something playable, so go back to [the editor](../editor.md#running-your-game) and press **Run**.

Back to the [User Guide](../README.md).
