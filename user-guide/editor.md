# The Editor

Where you build the game. It stays open while you play, so you can change something and try it again immediately.

```text
┌──────────────────────────────────────────────────────────────────────┐
│  Project name                                        Close Project   │
├───────────────┬──────────────────────────────────┬───────────────────┤
│               │  Add Object  Delete  Duplicate   │                   │
│               │                     Save   Run   │                   │
│               ├──────────────────────────────────┤                   │
│   HIERARCHY   │            WORKSPACE             │    ATTRIBUTES     │
│               │                                  │                   │
│  every object │   the game screen, on an         │  the selected     │
│  in the scene │   endless canvas                 │  object           │
└───────────────┴──────────────────────────────────┴───────────────────┘
```

Drag the dividers to resize any panel.

## Hierarchy

Every object in the scene.

- **Select:** click a row. This is what fills the Attributes panel.
- **Reorder:** drag rows. The order is for your readability and does not affect the game.

## Workspace

The canvas. The white rectangle is the **game screen**, which is what a player sees. The space around it is yours to work in.

| Action | How |
| --- | --- |
| Pan | drag empty canvas |
| Zoom | scroll, towards the pointer |
| Reframe the screen | the **Fit** button, bottom right |
| Select | click an object |
| Move | drag it |
| Resize | drag the handles on a selected object |

> Dragging and resizing edit that object's `Transform`, so the numbers in Attributes change as you work. Objects without a `Transform` are not drawn at all.

## Toolbar

- **Add Object:** adds a gameobject to the scene.
- **Delete:** removes the selected object.
- **Duplicate:** copies it, components and values included.
- **Save:** writes the scene to disk.
- **Run:** plays the game.

## Attributes

Everything about the selected object: its **name**, **group** and **id** at the top, then one card per component.

Each card can be:

- **collapsed** with the chevron, to get long cards out of the way
- **reordered** by dragging its handle, so what you touch often sits on top
- **removed** with the bin icon

**Add component** at the bottom lists everything not already on the object.

Edits apply as you make them:

- numbers commit on blur or `Enter`, `Escape` abandons
- out of range values are clamped, not rejected, so `900` in a colour channel becomes `255`

## Running your game

Press **Run**. The game opens in its own window and the editor stays open behind it.

- **Your project is never touched.** A run uses a throwaway copy of the scene.
- **Unsaved changes still run**, which is what makes trying something quick.
- **Stop** in the editor, or just close the player window. Either is noticed.

> Running does not save. Save when you want a change kept.

## Your first game

1. **Add Object.** Name it `Player` and set its group to `player`.
2. Add **Transform**, then **Color**.
3. Add **InputMovement**. Tick *Move horizontally* and *Move vertically*.
4. **Run**, and move with `A` `D` `W` `S`.
5. **Stop**, then **Save**.

> A new object has **no components at all**. Nothing appears on the canvas until step 2 gives it a `Transform`. An object you cannot see is almost always missing one.
