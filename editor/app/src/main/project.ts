import { app } from 'electron'
import { randomUUID } from 'crypto'
import { access, mkdir, readFile, rm, writeFile } from 'fs/promises'
import { basename, join } from 'path'
import { type ProjectSummary, type TempProjectSlot } from '../shared/project'

// The editor backend owns what a project is: its layout on disk, its
// metadata, and whether a folder is a valid one. Nothing here reads or
// writes a project's own files.
//
// What is kept here is the list of projects this user has opened, which is
// the editor's own history rather than project data. It lives beside the
// app's other settings so that removing a project folder, or editing one
// outside LevelCraft, cannot leave it inconsistent.
const RECENTS_FILE = 'recent-projects.json'
const MAX_RECENTS = 20

// Unity's convention: ~/Documents/<App> Projects/ on both Windows and macOS,
// not a different location per OS (see docs/client/approach.md §8)
export function getProjectsRoot(): string {
  return join(app.getPath('documents'), 'LevelCraft', 'Projects')
}

export async function ensureProjectsRoot(): Promise<string> {
  const root = getProjectsRoot()
  await mkdir(root, { recursive: true })
  return root
}

function recentsPath(): string {
  return join(app.getPath('userData'), RECENTS_FILE)
}

function isProjectSummary(entry: unknown): entry is ProjectSummary {
  if (typeof entry !== 'object' || entry === null) return false
  const candidate = entry as Record<string, unknown>
  return (
    typeof candidate.name === 'string' &&
    typeof candidate.path === 'string' &&
    typeof candidate.lastOpenedAt === 'string'
  )
}

async function readRecents(): Promise<ProjectSummary[]> {
  try {
    const parsed: unknown = JSON.parse(await readFile(recentsPath(), 'utf-8'))
    if (!Array.isArray(parsed)) return []
    // Written by an older build, or edited by hand: keep only entries that
    // still have the fields everything here depends on.
    return (parsed as unknown[]).filter(isProjectSummary)
  } catch {
    return []
  }
}

async function writeRecents(entries: ProjectSummary[]): Promise<void> {
  try {
    await writeFile(recentsPath(), JSON.stringify(entries, null, 2), 'utf-8')
  } catch (err) {
    // The history is a convenience; failing to record one should never stop
    // the project from opening.
    console.error('[project] failed to record the recent project:', (err as Error).message)
  }
}

async function exists(path: string): Promise<boolean> {
  try {
    await access(path)
    return true
  } catch {
    return false
  }
}

// The projects this user has opened, newest first.
//
// A folder that has since been moved or deleted is dropped rather than
// listed as something that cannot be opened.
export async function listProjects(): Promise<ProjectSummary[]> {
  const recents = await readRecents()
  const present: ProjectSummary[] = []
  for (const entry of recents) {
    if (await exists(entry.path)) {
      present.push(entry)
    }
  }
  if (present.length !== recents.length) {
    await writeRecents(present)
  }
  return present
}

// Records a project as opened, after the backend has accepted it.
//
// The name shown is the folder's, which is what the user typed when creating
// it and what they picked when opening one. The name inside the project's
// own metadata belongs to the backend.
export async function recordProjectOpened(projectPath: string): Promise<ProjectSummary> {
  const summary: ProjectSummary = {
    name: basename(projectPath),
    path: projectPath,
    lastOpenedAt: new Date().toISOString()
  }

  const rest = (await readRecents()).filter((entry) => entry.path !== projectPath)
  await writeRecents([summary, ...rest].slice(0, MAX_RECENTS))

  return summary
}

export async function forgetProject(projectPath: string): Promise<void> {
  await writeRecents((await readRecents()).filter((entry) => entry.path !== projectPath))
}

// Parent for throwaway run copies. The editor backend creates the project
// folder itself via /project/prepare-run; we only reserve parent + name.
const TEMP_PROJECT_DIR = 'levelcraft-play'

let activeTempProject: TempProjectSlot | null = null

export async function allocateTempProject(): Promise<TempProjectSlot> {
  await clearTempProject()

  const parentPath = join(app.getPath('temp'), TEMP_PROJECT_DIR)
  await mkdir(parentPath, { recursive: true })

  // Must match backend project-name regex: starts with a letter.
  const name = `play-${randomUUID()}`
  const path = join(parentPath, name)

  activeTempProject = { parentPath, name, path }
  return activeTempProject
}

export async function clearTempProject(): Promise<void> {
  if (!activeTempProject) return
  const { path } = activeTempProject
  activeTempProject = null
  try {
    await rm(path, { recursive: true, force: true })
  } catch (err) {
    console.error('[project] failed to clear the temporary game project:', (err as Error).message)
  }
}
