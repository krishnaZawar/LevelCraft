# LevelCraft User Guide

How to build a game in LevelCraft, written for the person making the game.

For the architecture and the decisions behind it, see [docs](../docs/) instead.

| Guide | What it covers |
| --- | --- |
| [The editor](./editor.md) | The panels, the canvas, and how to run your game |
| [Projects](./projects.md) | Creating one, what is inside it, and how to look after it |
| [Gameobjects](./gameobjects.md) | What an object is, its lifecycle, and how to compose one |
| [Components](./components.md) | Every component, its attributes, and what it depends on |

## The idea in one minute

A game is a **scene**. A scene holds **gameobjects**. An object is a name, a group, and a set of **components**.

An object does nothing on its own. Components give it everything: a position, a colour, movement, a body that collides.

```text
Scene
└── Gameobject  "Player"   group: player
    ├── Transform        where it is, how big
    ├── Color            what it looks like
    ├── InputMovement    moves when keys are pressed
    └── Collider         has a body that collides
```

You change what something *is* by changing what it carries. A player without `InputMovement` is scenery. Scenery with a `Collider` is a wall.

## Before you start

You need LevelCraft running. See [Getting started](../Readme.md#getting-started) for the prerequisites and the one command that starts it.
