# Gameobjects

Gameobjects are the building blocks of your game. A player, an enemy, a wall, or a coin are all gameobjects.

Every object in your scene is a gameobject. What makes them different is the components attached to them.

## Understanding gameobjects

A gameobject by itself has no appearance or behaviour. Components define what it looks like, where it is, and what it can do.

For example, adding a Transform gives an object a position and size, while Color gives it an appearance. Adding InputMovement allows it to respond to user input.

Rather than choosing predefined types like Player or Enemy, you build objects by combining the components they need.

Every gameobject has a few basic properties:

| Property | Purpose |
| --- | --- |
| **id** | Uniquely identifies the object and allows other components to reference it. |
| **name** | Identifies the object in the editor and Hierarchy. |
| **group** | Classifies the object alongside other objects. |
| **components** | Define the object's appearance and behaviour. |

You can view and edit these properties in the Attributes panel.

## Creating one

You can create and configure gameobjects directly from the editor.

1. Click **Add Object** in the toolbar. The new object appears in the Hierarchy and is selected automatically.
2. Set its **Name** in the Attributes panel.
3. Choose a **Group** to classify it.
4. Click **Add Component** to attach the components it needs.
5. Configure the component settings in their respective cards.

You can continue adding or changing components as needed.

For more information about navigating the editor, see [The Editor](./editor.md).

## Adding components

Think about what you want an object to do, then add the components that provide that functionality.

For example, start by creating a player that can appear in the scene and move using keyboard input:

| Component | Purpose |
| --- | --- |
| `Transform` | Sets the player's position and size. |
| `Color` | Makes the player visible. |
| `InputMovement` | Allows the player to move using keyboard input. |

Now, suppose you also want the player to collide with walls and other objects instead of passing through them. Add a `Collider`.

You might also want the player to have health so they can take damage during the game. Add a `Health` component.

> Each component adds a new capability to the same gameobject. You don't need to create a different type of object or replace the existing components. Just add what the player needs as your game develops.

## Groups

Groups let you classify gameobjects so components can target a particular set of objects instead of affecting everything.

For example, suppose you have a player, enemies, and coins in your scene. You want the player to take damage when colliding with enemies, but not when collecting coins.

You can assign all enemies to an enemies group and all coins to a coins group.

| Object | Group |
| --- | --- |
| Player | `player` |
| Enemy 1 | `enemies` |
| Enemy 2 | `enemies` |
| Coin 1 | `coins` |
| Coin 2 | `coins` |

> Use meaningful group names. Names like enemies, collectibles, and obstacles make their purpose clear.

## What's next?

Gameobjects get their functionality from components. Explore [Components](./components/README.md) to learn what each component does, how to configure it, and how different components work together to build your game.
