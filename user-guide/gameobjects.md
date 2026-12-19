# Gameobjects

A gameobject is the entity your game is built around. The player, an enemy, a wall, a coin, the floor: each one is a gameobject.

![The Hierarchy panel listing four gameobjects: Coin, Enemy, Player and Wall](./images/scene-objects.png)

Everything in your scene appears here, and all of it is the same kind of thing.

## Understanding gameobjects

An object by itself is close to nothing. It has no shape, no colour and no behaviour.

Everything you can see or notice about an object comes from the **components** attached to it. A square appears because the object carries a `Transform` and a `Color`. It moves because it carries `InputMovement`. It blocks the player because it carries a `Collider`.

So an object is not a kind of thing you pick from a list. It is a container, and what you put in it is what it becomes.

| An object is | |
| --- | --- |
| **id** | Assigned once and never changes. How other components point at this exact object |
| **name** | For you, so the hierarchy reads well |
| **group** | A label that classifies the object alongside others like it |
| **components** | Everything the object looks like and does |

The first three sit at the top of the Attributes panel.

![The name, group and id of the selected object at the top of the Attributes panel](./images/object-identity.png)

The id is the one you rarely touch but sometimes need: [ObjectFollow](./components/object-follow.md) asks for it when you point one object at another.

There is no player type or enemy type in LevelCraft. An object is a player because it carries `InputMovement`, and an enemy because it carries `OnCollisionDamage`.

> A new object has **no components at all**. It exists, but with no position and nothing to draw, so it stays invisible until you add a `Transform`.

## Creating one

1. **Add Object** in the toolbar. It appears in the Hierarchy and is selected for you.
2. **Name it** in the Attributes panel, so the hierarchy stays readable.
3. **Set its group**, which starts as the placeholder `Group`.
4. **Add components** from **Add component** at the bottom of the panel.
5. **Set their attributes** on each card.

Values apply the moment you commit them. **Save** is what makes them permanent.

## Building objects by composition

Ask what the thing needs to do, then add the components that do it.

**A player you can steer**

| Component | What it contributes |
| --- | --- |
| `Transform` | Somewhere to be, and a size |
| `Color` | Something to see |
| `InputMovement` | Moves when keys are held |
| `Collider` | A body, so walls stop it |

Stacked up in the Attributes panel, that is the whole player.

![The Player's component cards: Color, InputMovement, Collider, Health and Transform](./images/object-composition.png)

Nothing here says "player". It is a position, a colour, a response to keys, a body and some health. Take `InputMovement` away and the same object becomes scenery.

**A wall**

| Component | What it contributes |
| --- | --- |
| `Transform` | Somewhere to be, and a size |
| `Color` | Something to see |
| `Collider` (immovable) | A body that holds its ground |

The player and the wall share two thirds of their make-up. The difference between scenery and a character is one or two components, not two different kinds of thing.

Other objects follow the same pattern:

- **A coin:** `Transform` + `Color` + `Collider`
- **A chasing enemy:** `Transform` + `Color` + `Collider` + `ObjectFollow` + `OnCollisionDamage`

## Groups

A group is a label that classifies an object. Games are full of these classifications already: players, enemies, collectibles, obstacles. A group is where you write that down.

| Object | Group |
| --- | --- |
| Player | `player` |
| Coin 1 | `coins` |
| Coin 2 | `coins` |
| Coin 3 | `coins` |

Several objects share one group, and the group itself holds nothing. It carries no rules and no behaviour of its own. It is a name.

What makes it useful is that some components take a group as a setting. `OnCollisionDestroy` asks which groups to destroy, and `OnCollisionDamage` asks which group a damage rule applies to. Naming a group rather than an object means one setting covers every coin in the scene, including the ones you add later.

- **Choose group names early.** Changing one later means revisiting every component that refers to it.
- **A setting pointing at an unused group never fires**, and nothing warns you.
- The default group is `Group`, which is a placeholder worth changing.

## Lifecycle

### While you are editing

| Stage | What happens |
| --- | --- |
| **Created** | **Add Object** puts it in the scene with no components |
| **Composed** | Components are added, and their values apply as you set them |
| **Adjusted** | Dragging and resizing on the canvas edit its `Transform` |
| **Duplicated** | **Duplicate** makes a full copy, components and values included, under a new id |
| **Saved** | **Save** writes it into `scene.json` |
| **Deleted** | **Delete** removes it from the scene |

There is no apply step. A value is live the moment you commit it, and **Save** is what makes it permanent.

### While the game runs

| Stage | What happens |
| --- | --- |
| **Loaded** | **Run** loads the scene, and every object is instantiated with its components |
| **Simulated** | Each frame, components act and the engine applies the results |
| **Destroyed** | An object hit by an `OnCollisionDestroy` rule is removed for the rest of that run |
| **Discarded** | **Stop** ends the run and throws the whole thing away |

**A run never changes your project.** Objects destroyed, health lost, positions moved: none of it is written back. Press Run again and everything is where you left it.

That is what makes a run safe for trying things out.

Next: [Components](./components/), for what each one does and what it needs.
