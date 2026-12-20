# The Editor

The editor is where you build and test your game. It brings together everything you need to create a scene, arrange its objects, configure their components, and see how your game looks when running.

![The LevelCraft editor, with its four regions marked](./images/editor-layout.png)

The editor is divided into four main areas:

| | Region | Purpose |
| --- | --- | --- |
| 1 | **Hierarchy** | View and select objects in your scene. |
| 2 | **Toolbar** | Scene Actions, Save & Run |
| 3 | **Workspace** | Arrange objects and see how your game is laid out. |
| 4 | **Attributes** | View and configure the selected object's components. |

## Working with the scene

The Workspace is where you arrange the objects that make up your game.

![The workspace, with the game screen, a selected object and the zoom controls marked](./images/workspace.png)

The **outlined rectangle (1)** represents the game screen. Objects inside this area are visible when the game runs. You can also place objects outside it while working on your scene.

**Select an object (2)** to move or resize it directly on the workspace. Drag the object to change its position, or use its handles to resize it.

You can navigate the workspace using the **zoom controls (3)**, or by dragging an empty area to pan and scrolling to zoom towards the pointer. Select Fit to bring the game screen back into view.

## Selecting and managing objects

The Hierarchy lists all the objects in your current scene.

![The Hierarchy panel with the selected object highlighted](./images/hierarchy.png)

Select an object from the list to work with it. Its details will appear in the Attributes panel, where you can view and configure its behaviour.

You can also drag objects in the Hierarchy to change their order. This only affects how they are organized in the editor, not how the game behaves.

Use the toolbar to manage objects:

| | Action | Description |
| --- | --- | --- |
| 1 | **Add Object** | Create a new gameobject in the scene. |
| 2 | **Delete** | Removes the selected gameobject |
| 3 | **Duplicate** | Create a copy of the selected gameobject, including its components and their values. |

## Configuring objects

The Attributes panel displays the details of the currently selected gameobject.

![The Attributes panel, with the identity block, a component card and Add component marked](./images/attributes.png)

Here you can change the object's name and group, and manage its components.

Each component has its own card containing the settings that control its appearance or behaviour.

To add a component, select **Add Component** at the bottom of the panel. The list shows the components available to add to the selected object. Components already attached to it are not shown.

For details about individual components and their settings, see the [Components guide](./components/).

## Running your game

Once you've arranged your objects and configured their components, you can try your game.

**Click Run in the toolbar to open the game in a separate window**. The editor remains open, so you can return to it, make changes, and run the game again.

![A game running in the player window](./images/game-running.png)

Running the game uses the current scene, including unsaved changes. Changes made while playing do not modify your project.

To finish a run, click Stop in the toolbar or close the player window.

> Use Save in the toolbar whenever you want to keep your scene changes.

## Next step

Now that you're familiar with the editor, let's start adding objects to your scene.

Continue to [Gameobjects](./gameobjects.md).