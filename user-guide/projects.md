# Projects

A project is one game, and it is just a folder. Copy it, back it up, or put it under version control like anything else.

## Creating one

LevelCraft opens on the project screen.

- **New Project:** name it and go. Created under `~/Documents/LevelCraft/Projects/`.
- **Open Existing:** point at a folder you already have.
- **Recent projects** are listed, newest first.

A project can live anywhere. Only the ones in the Projects folder are listed automatically.

## What is inside

```text
My Game/
├── project.json    what this project is
└── scene.json      the game itself
```

- **`project.json`:** id, name, created and last opened. The editor maintains it.
- **`scene.json`:** your game. Every object, component and value.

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

You never have to read this, but it helps when a game is misbehaving.

## Saving

**Save** writes `scene.json`. Nothing else does.

- **Running does not save.** A run uses a throwaway copy, so playing cannot overwrite your project.
- **Closing does not save.** Save first if you want the change kept.

## Maintenance

- **Version control:** worth it. `scene.json` is text, and object ids are stable across saves, so a diff shows what actually changed.
- **Copy:** copy the folder. Nothing outside it is needed.
- **Rename:** safe. The editor shows the name from `project.json`; the folder name is just a folder name. Renaming it drops the project off the recent list until you open it again.
- **Delete:** delete the folder.

## When a project will not open

| What you see | Why |
| --- | --- |
| Missing from recents | The folder moved or was renamed. Use **Open Existing**. |
| An error on opening | `scene.json` is invalid, or was written by an older engine whose format has since changed. |

> The scene format follows the engine, and the engine is still early. A project saved by a much older build may no longer load. Version control is the cheapest protection while that is true.
