# LevelCraft User Guide

How to build a game in LevelCraft, for the person making the game rather than
the person making the engine.

If you are after the architecture and the decisions behind it, that lives in
[docs](../docs/) instead.

## Start here

| Guide | What it covers |
| --- | --- |
| [The editor](./editor.md) | The panels, how to move around the canvas, and how to run your game |
| [Projects](./projects.md) | Creating a project, what is inside one, and how to look after it |
| [Gameobjects](./gameobjects.md) | What an object is, its lifecycle, and how to compose one |
| [Components](./components.md) | Every component, its attributes, what it needs, and worked examples |

## The idea in one minute

A game is a **scene**. A scene holds **gameobjects**. An object is a name, a
group, and a set of **components**.

An object does nothing on its own. Components give it everything: a position, a
colour, movement, a body that collides. You build behaviour by choosing which
components an object carries, not by writing code.

```text
Scene
└── Gameobject  "Player"   group: player
    ├── Transform        where it is, how big
    ├── Color            what it looks like
    ├── InputMovement    moves when keys are pressed
    └── Collider         has a body that collides
```

Change what an object is by changing what it carries. A Player without
`InputMovement` is scenery. Scenery with a `Collider` is a wall.

## Before you start

You will need LevelCraft running. See
[Getting started](../Readme.md#getting-started) in the readme for the
prerequisites and the one command that starts it.
