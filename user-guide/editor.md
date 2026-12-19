# The Editor

Where you build the game. It stays open while you play, so you can change something and try it again immediately.

![The LevelCraft editor, with its four regions marked](./images/editor-layout.png)

| | Region | What it is for |
| --- | --- | --- |
| 1 | **Hierarchy** | Every object in the scene |
| 2 | **Toolbar** | Scene actions, plus Save and Run |
| 3 | **Workspace** | The canvas you lay the game out on |
| 4 | **Attributes** | Everything about the selected object |

Drag the dividers to resize any panel.

## Hierarchy

Every object in the scene, listed by name.

![The Hierarchy panel with the selected object highlighted](./images/hierarchy.png)

1. The **selected** object. Click a row to select it, and the Attributes panel fills with it.

Drag rows to reorder them. The order is for your readability and does not affect the game.

## Workspace

Your game is laid out here.

![The workspace, with the game screen, a selected object and the zoom controls marked](./images/workspace.png)

1. The **game screen**. Everything inside this rectangle is what a player sees. The space around it is yours to work in, so you can park objects outside the frame while you build.
2. A **selected object**, with handles for resizing. Drag the object to move it, drag a handle to resize it.
3. The **zoom level** and **Fit**, which reframes the game screen when you have scrolled away from it.

Pan by dragging empty canvas, and zoom by scrolling towards the pointer.

> Moving and resizing on the canvas edit that object's `Transform`, so the numbers in Attributes change as you work. Objects without a `Transform` are not drawn at all.

## Attributes

Everything about the selected object.

![The Attributes panel, with the identity block, a component card and Add component marked](./images/attributes.png)

1. **Name**, **group** and **id**. The name is for you, the group classifies the object, and the id is how other components point at this exact object.
2. One **card per component**, which is where you configure behaviour.
3. **Add component**, which lists everything not already on the object.

Edits apply as you make them. There is no apply step.

- Numbers commit when you leave the field or press `Enter`. `Escape` abandons the edit.
- Out of range values are clamped rather than rejected, so `900` in a colour channel becomes `255`.

### Component cards

Each component gets a card.

![A component card, with its drag handle, collapse control, remove button and attributes marked](./images/component-card.png)

1. **Drag the handle** to reorder cards, so what you touch often sits on top.
2. **Collapse** with the chevron, to get long cards out of the way.
3. **Remove the component** with the bin icon.
4. The component's **attributes**, which is what you actually set.

Card order is for your convenience only. It does not change how the game behaves.

### Adding a component

![The Add component list, open on an object with no components yet](./images/add-component.png)

1. **Add component** at the bottom of the panel.
2. The list shows every component **not already on the object**, so it gets shorter as you add them.

See [Components](./components/) for what each one does.

## Toolbar

![The toolbar, with each action marked](./images/toolbar.png)

| | Action | What it does |
| --- | --- | --- |
| 1 | **Add Object** | Adds a gameobject to the scene |
| 2 | **Delete** | Removes the selected object |
| 3 | **Duplicate** | Copies it, components and values included |
| 4 | **Save** | Writes the scene to disk |
| 5 | **Run** | Plays the game |

## Running your game

Press **Run**. The game opens in its own window and the editor stays open behind it.

![A game running in the player window](./images/game-running.png)

- **Your project is never touched.** A run works on a throwaway copy of the scene.
- **Unsaved changes still run**, which is what makes trying something quick.
- **Stop** in the toolbar, or just close the player window. Either is noticed.

> Running does not save. Save when you want a change kept.

Next: [Gameobjects](./gameobjects.md), to build the things your game is made of.
