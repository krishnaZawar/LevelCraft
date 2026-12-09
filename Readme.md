<h1 align="center">LevelCraft</h1>

<p align="center">
  A visual, no-code 2D game engine for creating games through composable objects and behaviours.
  <br />
  <strong>Create. Compose. Play.</strong>
</p>

<p align="center">
  <a href="https://github.com/krishnaZawar/LevelCraft/actions/workflows/ci.yaml"><img alt="CI" src="https://github.com/krishnaZawar/LevelCraft/actions/workflows/ci.yaml/badge.svg?branch=master" /></a>
  <img alt="Status" src="https://img.shields.io/badge/status-active_development-orange?style=flat" />
  <a href="https://go.dev/"><img alt="Go" src="https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go&logoColor=white" /></a>
  <a href="https://www.typescriptlang.org/"><img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-007ACC?style=flat&logo=typescript&logoColor=white" /></a>
  <a href="https://www.electronjs.org/"><img alt="Electron" src="https://img.shields.io/badge/Electron-47848F?style=flat&logo=electron&logoColor=white" /></a>
</p>

<p align="center">
  <a href="#features">Features</a> ·
  <a href="#getting-started">Getting started</a> ·
  <a href="#see-it-in-action">See it in action</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="#project-status">Project status</a>
</p>

---

LevelCraft provides a visual environment for turning game ideas into playable experiences. Focus on designing scenes and defining how objects behave, while the engine takes care of the underlying systems.

The goal is to shorten the distance between an idea and a playable game, giving creators more time to design, experiment, and iterate and less time engineering the machinery underneath.

## Why LevelCraft?

Creating a game shouldn't begin with building the technology needed to create one.

A simple game idea can quickly turn into engineering work — managing entities, state, events, persistence, runtime systems, and the infrastructure sitting between an idea and something playable.

LevelCraft moves that complexity **from the creator to the engine**.

The creator should think about:

```text
What exists?
What can happen?
How do things interact?
What makes this game fun?
```
not how to implement the machinery that makes those things possible.

The goal is to make the path from `idea → game → play` shorter, simpler, and more accessible.

```
Less time building the engine. More time building the game.
```

## Features

LevelCraft brings game creation into a visual, component-based workflow. Build scenes by composing gameobjects, configure their behaviour, and see your game come to life.

- **Project management:** Create and manage game projects.
- **Scene composition:** Build scenes by adding, duplicating, and organizing gameobjects.
- **Composable behaviour:** Configure gameobjects by attaching components that define their appearance and behaviour.
- **Visual editing:** Arrange objects on an infinite canvas with pan, zoom, and a clearly marked game viewport.
- **Direct manipulation:** Position and resize objects directly on the canvas.
- **Play and iterate:** Run games in a separate player window and return to the editor to continue working.

## Getting started

### Prerequisites

| | Version |
| --- | --- |
| [Go](https://go.dev/dl/) | 1.26.1 |
| [Node.js](https://nodejs.org/) | 22 |

### Installation

Clone the repository:

```bash
git clone https://github.com/krishnaZawar/LevelCraft.git
cd LevelCraft
```

Install dependencies for the editor and player clients:

```bash
(cd editor/app && npm install)
(cd builder/app && npm install)
```

### Running LevelCraft

Start the application through the orchestrator:

```bash
cd orchestrator
go run ./cmd
```

The orchestrator starts the application and its required processes.

> Run the command from the `orchestrator` directory because the application resolves its services using relative paths.

## See it in action

Watch LevelCraft in action as a simple game is created, configured, and played using the visual editor.

https://github.com/user-attachments/assets/31e23961-a01e-4204-ac6a-3cc71c3a8d2e

## Documentation

Whether you're getting started with LevelCraft or looking to understand how it works, the following resources can help.

- **[User Guide](./user-guide/)**: Build a game in LevelCraft, covering the editor, projects, gameobjects, and every component.
- **[Architecture Documentation](./docs/)**: Explore the architecture, system design, and technical decisions behind LevelCraft.

| Guide | What it covers |
| --- | --- |
| [The editor](./user-guide/editor.md) | The panels, the canvas, and how to run your game |
| [Projects](./user-guide/projects.md) | Creating a project, what is inside one, and how to look after it |
| [Gameobjects](./user-guide/gameobjects.md) | What an object is, its lifecycle, and how to compose one |
| [Components](./user-guide/components.md) | Every component, its attributes, and what it depends on |

> **Note:** The User Guide follows the engine, which is still early. It is kept in step with what is actually implemented rather than what is planned.

## Project status

LevelCraft is in active development, with its core game creation workflow already functional.

You can already use LevelCraft to:

- **Create**: Set up projects, add gameobjects, and configure components.
- **Compose**: Arrange and manipulate objects visually on the canvas.
- **Play**: Run games in a separate player window and return to the editor to continue making changes.

The engine currently offers a growing set of composable components, with more game-making capabilities being developed.

Contributions, feedback, and suggestions are welcome!

---

<p align="center">
  <strong>LevelCraft — Create. Compose. Play.</strong>
</p>
