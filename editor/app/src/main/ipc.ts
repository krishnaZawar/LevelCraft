import { dialog, ipcMain } from 'electron'
import {
  allocateTempProject,
  clearTempProject,
  ensureProjectsRoot,
  forgetProject,
  listProjects,
  recordProjectOpened
} from './project'

export function registerProjectIpcHandlers(): void {
  // Created on demand: a new project is about to be written into it.
  ipcMain.handle('project:getRoot', () => ensureProjectsRoot())

  ipcMain.handle('project:list', () => listProjects())

  ipcMain.handle('project:recordOpened', (_event, projectPath: string) =>
    recordProjectOpened(projectPath)
  )

  ipcMain.handle('project:forget', (_event, projectPath: string) => forgetProject(projectPath))

  ipcMain.handle('project:browseForFolder', async () => {
    const result = await dialog.showOpenDialog({
      properties: ['openDirectory'],
      title: 'Open LevelCraft Project'
    })
    if (result.canceled || result.filePaths.length === 0) return null
    return result.filePaths[0]
  })
}

// Reserves a temp path for a run; the editor backend creates/deletes the project.
export function registerGameIpcHandlers(): void {
  ipcMain.handle('game:allocateTempProject', () => allocateTempProject())
  ipcMain.handle('game:clearTempProject', () => clearTempProject())
}
