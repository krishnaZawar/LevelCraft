# Projects

A project is one game. It is a folder on your machine, which means it is yours
to copy, back up, rename or put under version control like anything else.

## Creating one

Start LevelCraft and you land on the project screen.

- **New Project** names a project and creates it for you
- **Open Existing** points at a folder you already have

Projects you have opened before are listed, most recent first, so the usual
path is one click.

New projects are created under your documents folder:

```text
~/Documents/LevelCraft/Projects/<your project>/
```

You can keep a project anywhere. Only the ones in that folder are listed for
you automatically; anything else is opened with **Open Existing**.

## What is inside

```text
My Game/
├── project.json    what this project is
└── scene.json      the game itself
```

**`project.json`** is the project's identity: its id, its name, when it was
created, when it was last opened. The editor maintains it.

**`scene.json`** is your game. Every object, every component, every value you
set. It is plain JSON, so it diffs and merges like any other source file.

```json
[
  {
    "id": "36c155ce-89c2-49e9-a4e8-...",
    "name": "Player",
    "group": "player",
    "components": [
      { "name": "Transform", "data": { "x": 200, "y": 200, "w": 60, "h": 60 } },
      { "name": "Color", "data": { "r": 240, "g": 170, "b": 60, "a": 255 } }
    ]
  }
]
```

You are not expected to edit this by hand, but nothing stops you, and being
able to read it is useful when a game is not behaving.

## Saving

**Save** writes the scene to `scene.json`. Nothing else writes it.

Two things worth knowing:

- **Running does not save.** A run uses a throwaway copy, so playing can never
  overwrite your project. Unsaved changes are still used for the run.
- **Closing the project does not save.** Save before you close if you want the
  change kept.

## Looking after a project

**Version control works well.** `scene.json` is text and diffs sensibly, so a
project is worth committing. Each object has a stable id that survives saves,
so a diff shows what actually changed rather than renumbering everything.

**Copying a project** is copying the folder. Nothing outside it is needed.

**Renaming** is safe: the name shown in the editor comes from `project.json`,
and the folder name is only a folder name. Renaming the folder will drop it off
the recent list until you open it again.

**Deleting** is deleting the folder.

## When a project will not open

| What you see | Why |
| --- | --- |
| Not in the recent list | The folder moved or was renamed. Use **Open Existing**. |
| An error on opening | `scene.json` is not valid, or was written by an older version of the engine whose format has since changed. |

The scene format follows the engine, and the engine is still early. A project
saved by a much older build may no longer load. Keeping projects under version
control is the cheapest protection while that is still true.
