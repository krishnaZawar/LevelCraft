# LevelCraft Project Structure

## Purpose

The project structure separates user-facing project content from LevelCraft-managed metadata. It provides predictable locations for project data and a consistent naming convention for persisted entities.

The backend is the authority for creating, validating, discovering, loading, and saving project data. The editor interacts with project content through backend APIs rather than independently defining the on-disk structure.

## Project directory

```text
MyProject/
├── .levelcraft/
│   └── project.json
└── scenes/
    └── game.scene.json
```

### Project root — `MyProject/`

The project root is the directory selected when creating or opening a project. It contains the LevelCraft metadata directory and the directories holding project content.

### LevelCraft metadata — `.levelcraft/`

This directory contains metadata used internally by LevelCraft to manage the project. Keeping it separate from user-facing content avoids mixing project-management information with scenes and other resources.

#### `project.json`

Stores project-level metadata, including:

- Project ID
- Project name
- Schema version
- Creation timestamp
- Last-opened timestamp

Additional project-level settings and metadata can be added here as project capabilities evolve.

The file describes the project itself; scene contents are stored separately.

### Scenes — `scenes/`

This directory contains the project's scene files.

Scene files are stored directly inside this directory. The Project API resolves scene names to their corresponding files, so callers do not need to construct filesystem paths themselves.

#### Scene filenames

Scene files follow the naming convention:

```text
<name>.scene.json
```

For example:

```text
game.scene.json
```

The `.scene` portion identifies the entity type, while `.json` identifies the serialization format. The file contents are JSON; the filename convention does not imply a different serialization format.

## Scene data structure

A scene file contains scene-level metadata and its game object collection. The scene's name and identity are stored in the scene data rather than being inferred solely from its filename.

Each scene contains:

- `name`: the scene's explicit name.
- `id`: a stable identifier for the scene.
- `createdTime`: the timestamp at which the scene was created.
- `updatedTime`: the timestamp at which the scene was last updated.
- `gameobjects`: an array containing the scene's game objects.

Example serialized scene:

```json
{
  "name": "Game",
  "id": "scene-unique-id",
  "createdTime": "2026-12-26T10:00:00Z",
  "updatedTime": "2026-12-26T10:00:00Z",
  "gameobjects": [
    {
      "...": "game object data"
    }
  ]
}
```

The example illustrates the structure; the exact ID-generation strategy, timestamp representation, and game object fields are defined by the scene implementation.

The `gameobjects` key makes the collection an explicit part of the scene schema and leaves room for additional scene-level fields. The serialized collection is an array, while the runtime representation may use a map keyed by game object ID for efficient lookup.

## Entity file naming convention

Where applicable, persisted entity files follow:

```text
<name>.<entity-type>.json
```

Examples:

| Entity | Example filename |
|---|---|
| Scene | `game.scene.json` |
| Prefab | `enemy.prefab.json` |

This convention makes the entity type apparent from the filename while retaining JSON as the serialization format.

## Scene discovery and path handling

Scene discovery is scoped to the project's `scenes/` directory. Scene files are identified using the supported scene filename convention.

The backend resolves scene paths internally. Callers work with scene names through the Project API rather than constructing filesystem paths. Resolved paths must remain within the project directory; scene names or paths must not allow access to files outside the project.

## Future extensions

The project structure leaves room for additional entity types, resource management, and richer project metadata as LevelCraft evolves.

### Additional entity types

New persisted entity types can have dedicated directories and use the same filename convention. For example:

```text
MyProject/
├── .levelcraft/
│   └── project.json
├── scenes/
│   └── game.scene.json
└── prefabs/
    └── enemy.prefab.json
```

Other resource categories, such as assets, can follow the same organization.

### Resource registries and stable identity

If resources need stable references that remain valid when files are renamed or moved, category-level metadata registries can be introduced under `.levelcraft/`.

For example:

```text
MyProject/
├── .levelcraft/
│   ├── project.json
│   ├── scenes.json
│   └── assets.json
├── scenes/
│   └── game.scene.json
└── assets/
    └── character.png
```

A category manifest could store stable resource IDs, their current project-relative locations, and relevant metadata. Entity files would continue to contain the actual resource data, while other entities could refer to resources by ID.

The backend could load these manifests when opening a project and maintain ID-to-location mappings in memory. Resource operations would update the resource file and its registry entry together. This avoids having to parse every resource file to reconstruct identity mappings during normal project loading.

### Expanded project organization

The project structure can support further resource categories and organization capabilities, including nested folders, resource movement, and renaming. These operations would be coordinated by the backend so that filesystem changes and any associated metadata remain consistent.
