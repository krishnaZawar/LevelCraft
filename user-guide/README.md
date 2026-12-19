# LevelCraft User Guide

How to build a game in LevelCraft, written for the person making the game.

## Start here

New to LevelCraft? Read these in order. Each page ends with a link to the next, so you can go
straight through, and it takes about ten minutes to get something playable.

| | Guide | What you will do |
| --- | --- | --- |
| 1 | [Projects](./projects.md) | Create a project and open it |
| 2 | [The editor](./editor.md) | Find your way around the panels and run your game |
| 3 | [Gameobjects](./gameobjects.md) | Build the things your game is made of |
| 4 | [Components](./components/) | Give them appearance and behaviour |

## The idea in one minute

A game is a **scene**. A scene holds **gameobjects**. An object is a name, a group, and a set of **components**.

An object does nothing on its own. Components give it everything: a position, a colour, movement, a body that collides.

![The LevelCraft editor, showing a scene with four gameobjects](./images/editor-overview.png)

You change what something *is* by changing what it carries. A player without `InputMovement` is scenery. Scenery with a `Collider` is a wall.

## Before you start

You need LevelCraft running. See [Getting started](../Readme.md#getting-started) for the prerequisites and the one command that starts it.

For the architecture and the decisions behind it, see [docs](../docs/) instead.
