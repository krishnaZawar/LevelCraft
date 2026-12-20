# Components

Components give gameobjects their appearance and behaviour. Each component adds a specific capability, and you can combine them to build different kinds of objects.

## The components

| Component | Description |
| --- | --- |
| [Transform](./transform.md) | Defines an object's position and size. |
| [Color](./color.md) | Gives an object its visual appearance. |
| [InputMovement](./input-movement.md) | Allows an object to move based on user input. |
| [ObjectFollow](./object-follow.md) | Makes an object follow another object. |
| [Collider](./collider.md) | Allows an object to participate in collisions. |
| [Health](./health.md) | Tracks an object's health. |
| [OnCollisionDestroy](./on-collision-destroy.md) | Destroys objects when they collide with specified groups. |
| [OnCollisionDamage](./on-collision-damage.md) | Deals damage to objects when they collide. |

## Adding and removing components

Select a gameobject, then click **Add Component** at the bottom of the Attributes panel.

![The Add component list, open on an object with no components yet](../images/add-component.png)

The list only shows components that the object doesn't already have. Each component can only be added once.

After adding a component, its settings appear in a component card.

![A component card, with its drag handle, collapse control, remove button and attributes marked](../images/component-card.png)

1. **Drag handle:** Reorder component cards. This only changes their arrangement in the editor.
2. **Collapse:** Hide the component's settings to keep the panel tidy.
3. **Remove:** Remove the component from the gameobject.
4. **Attributes:** View and configure the component's settings.

## Component requirements

Some components depend on other components to work.

For example, Color requires a Transform on the same gameobject to display it. Collision-based components require Collider components on both objects involved in the collision. Similarly, OnCollisionDamage requires Health on the object receiving damage.

Requirements can vary between components and may involve other gameobjects. Check the individual component guides for their specific requirements.

## Combining components

Components become more useful when combined. Here are a couple of examples showing how they can work together.

### An enemy that follows and damages the player

Start with two gameobjects:

| Object | Components |
| --- | --- |
| Player | Transform, Color, Collider, InputMovement, Health |
| Enemy | Transform, Color, Collider, ObjectFollow, OnCollisionDamage |

Configure the enemy's ObjectFollow to target the player's ID.

Then configure OnCollisionDamage to target the player group and set its damage to 10 with a cooldown of 1000 milliseconds.

Now the enemy follows the player and deals damage when they collide.

### Coins that disappear when collected

Give the player an OnCollisionDestroy component and the coins a Collider.

Set the player's Groups Destroyed setting to coins, and assign the same group to every coin.

Now, when the player touches a coin, it is destroyed. Any new coins assigned to the same group will behave the same way.
