# The Editor

Where a game is built. The editor opens on your project and stays open while
you play it, so you can change something and try it again straight away.

## The layout

```text
┌──────────────────────────────────────────────────────────────────────┐
│  Project name                                        Close Project   │
├───────────────┬──────────────────────────────────┬───────────────────┤
│               │  Add Object  Delete  Duplicate   │                   │
│               │                     Save   Run   │                   │
│               ├──────────────────────────────────┤                   │
│   HIERARCHY   │                                  │    ATTRIBUTES     │
│               │            WORKSPACE             │                   │
│  every object │                                  │  the selected     │
│  in the scene │     the game screen, on an       │  object's name,   │
│               │     endless canvas               │  group and        │
│               │                                  │  components       │
└───────────────┴──────────────────────────────────┴───────────────────┘
```

All three panels can be resized by dragging the dividers between them.

## Hierarchy

Every object in the scene, in one list. Click a row to select it, which is what
fills the Attributes panel on the right.

Rows can be **dragged to reorder** them. The order is yours to arrange for
readability and does not change how the game behaves.

## Workspace

The canvas your game is laid out on. It is endless: the white rectangle marks
the **game screen**, which is what a player sees, and the space around it is
yours to work in.

| Action | How |
| --- | --- |
| Pan | drag an empty part of the canvas |
| Zoom | scroll, which zooms towards the pointer |
| Frame the screen again | the **Fit** button, bottom right |
| Select an object | click it |
| Move an object | drag it |
| Resize an object | drag the handles on a selected object |

Dragging and resizing edit that object's `Transform`, so the numbers in the
Attributes panel change as you move things. Only objects with a `Transform` are
drawn, since without one there is nowhere to draw them.

## The toolbar

| Button | What it does |
| --- | --- |
| **Add Object** | adds a new gameobject to the scene |
| **Delete** | removes the selected object |
| **Duplicate** | copies the selected object, components and all |
| **Save** | writes the scene to disk |
| **Run** | plays the game |

## Attributes

Everything about the selected object.

At the top, its **name**, its **group**, and its **id**. The name is for you;
the group is how other components refer to a set of objects, so it is worth
choosing deliberately (see [Gameobjects](./gameobjects.md#groups)).

Below that, one **card per component**. Each card can be:

- **collapsed** with the chevron, to get long cards out of the way
- **reordered** by dragging the handle, so the ones you touch often sit on top
- **removed** with the bin icon

Edits apply as you make them. A number commits when you leave the field or
press Enter, and Escape abandons it. Values are clamped to what the component
accepts rather than rejected, so typing `900` into a colour channel gives you
`255`.

At the bottom, **Add component** lists everything not already on the object.

## Running your game

Press **Run**. The game opens in its own player window, and the editor stays
open behind it.

Your game runs from a **throwaway copy** of the scene, so playing never
overwrites your project. Anything you changed but did not save is still used
for the run, which is what makes trying something quick.

Press **Stop** in the editor, or just close the player window, and you are back
to editing. Closing the player is noticed either way, so a crash or a stray
close leaves the editor fine.

> Running does not save. Save when you want the change kept.

## A first game in five steps

1. **Add Object**, and in Attributes name it `Player` and set its group to
   `player`
2. Add **Transform**, then **Color**, so it has a place on the canvas and
   something to see
3. Add **InputMovement**, tick *Move horizontally* and *Move vertically*
4. Press **Run** and move with `A` `D` `W` `S`
5. Press **Stop**, then **Save**

A new object starts with **no components at all**, so nothing appears on the
canvas until step 2 gives it a `Transform`. An object you cannot see in the
workspace is almost always an object without one.
