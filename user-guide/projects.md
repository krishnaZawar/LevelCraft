# Projects

A project is one game, and it is just a folder. Everything your game needs lives inside it.

## Creating a project

LevelCraft opens on the project screen.

![The project screen, with New Project, Open Existing and the recent projects list marked](./images/project-screen.png)

1. **New Project** creates a project from scratch.
2. **Open Existing** points at a project folder you already have.
3. **Recent projects** are listed newest first. Click one to reopen it.

Click **New Project** and give it a name.

![The New project dialog, with the project name filled in](./images/new-project.png)

The name has to start with a letter, then use letters, numbers, dots, underscores or hyphens. **Spaces are not allowed**, so `my first game` is rejected and `my-first-game` works.

**Create** makes the project under `~/Documents/LevelCraft/Projects/` and opens it straight away.

You land in the editor with an empty scene, ready to add your first object.

## Opening a project

| You want to | Do this |
| --- | --- |
| Reopen something recent | Click it in the recent list |
| Open a project kept elsewhere | **Open Existing**, then pick the folder |

A project can live anywhere on disk. Only the ones under the Projects folder are listed automatically, so anything else is opened with **Open Existing** the first time.

## What is in a project folder

```text
my-first-game/
├── project.json    what this project is
└── scene.json      the game itself
```

- **`project.json`** holds the name and the dates. The editor maintains it, so you never edit it by hand.
- **`scene.json`** is your game: every object, every component, every value.

That is the whole project. Copy the folder to back it up, or put it under version control. `scene.json` is text and object ids stay the same across saves, so a diff shows what actually changed.

> Scenes and assets will get their own folders as those features arrive. Today everything lives in these two files.

## Saving your work

**Save** in the toolbar writes `scene.json`. Nothing else writes it.

- **Running does not save.** A run works on a throwaway copy, so playing can never overwrite your project.
- **Closing does not save.** **Close Project** discards anything unsaved without warning.

> Save before you close the project or quit LevelCraft. It is the one step that is easy to forget and impossible to undo.

## When a project will not open

| What you see | What happened | What to do |
| --- | --- | --- |
| It is missing from the recent list | The folder moved or was renamed | Use **Open Existing** and point at it |
| An error when you open it | `project.json` is missing or is not valid JSON | Restore the folder from a copy or from version control |
| An error when you open it | `scene.json` is missing | The project is incomplete. Restore it from a copy |

Both files have to be present and readable for a project to open. If you copied a project by hand, check that neither was left behind.

> The scene format follows the engine, and the engine is still early. A project saved by a much older build may no longer load, which is the cheapest reason to keep your projects under version control.

Next: [The editor](./editor.md), to find your way around.
