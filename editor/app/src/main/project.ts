import { app } from 'electron'
import { randomUUID } from 'crypto'
import { mkdir, readdir, readFile, rm, writeFile } from 'fs/promises'
import { join } from 'path'
import {
  type ProjectApiResult,
  type ProjectManifest,
  type ProjectSummary,
  type TempProjectSlot
} from '../shared/project'

const MANIFEST_FILE = 'project.json'

// Unity's convention: ~/Documents/<App> Projects/ on both Windows and macOS,
// not a different location per OS (see docs/client/approach.md §8)
export function getProjectsRoot(): string {
  return join(app.getPath('documents'), 'LevelCraft', 'Projects')
}

async function ensureProjectsRoot(): Promise<string> {
  const root = getProjectsRoot()
  await mkdir(root, { recursive: true })
  return root
}

function toSummary(manifest: ProjectManifest, projectPath: string): ProjectSummary {
  return {
    id: manifest.id,
    name: manifest.name,
    path: projectPath,
    lastOpenedAt: manifest.lastOpenedAt
  }
}

async function readManifest(projectPath: string): Promise<ProjectManifest | null> {
  try {
    const raw = await readFile(join(projectPath, MANIFEST_FILE), 'utf-8')
    return JSON.parse(raw) as ProjectManifest
  } catch {
    return null
  }
}

async function writeManifest(projectPath: string, manifest: ProjectManifest): Promise<void> {
  await writeFile(join(projectPath, MANIFEST_FILE), JSON.stringify(manifest, null, 2), 'utf-8')
}

export async function listProjects(): Promise<ProjectSummary[]> {
  const root = await ensureProjectsRoot()
  const entries = await readdir(root, { withFileTypes: true })

  const summaries: ProjectSummary[] = []
  for (const entry of entries) {
    if (!entry.isDirectory()) continue
    const projectPath = join(root, entry.name)
    const manifest = await readManifest(projectPath)
    if (!manifest) continue
    summaries.push(toSummary(manifest, projectPath))
  }

  summaries.sort((a, b) => b.lastOpenedAt.localeCompare(a.lastOpenedAt))
  return summaries
}

// Reads project.json for the UI summary. Creation/validation of projects is
// the editor backend's job; this only confirms a folder looks openable.
export async function openProjectFromPath(projectPath: string): Promise<ProjectApiResult> {
  const manifest = await readManifest(projectPath)
  if (!manifest) {
    return {
      ok: false,
      error: 'invalid-project',
      message: 'That folder does not contain a valid LevelCraft project.json.'
    }
  }

  manifest.lastOpenedAt = new Date().toISOString()
  try {
    await writeManifest(projectPath, manifest)
  } catch (err) {
    return { ok: false, error: 'io-error', message: (err as Error).message }
  }

  return { ok: true, project: toSummary(manifest, projectPath) }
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
