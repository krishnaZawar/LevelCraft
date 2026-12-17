import { dialog, ipcMain } from 'electron'
import {
  allocateTempProject,
  clearTempProject,
  getProjectsRoot,
  listProjects,
  openProjectFromPath
} from './project'

export function registerProjectIpcHandlers(): void {
  ipcMain.handle('project:getRoot', () => getProjectsRoot())

  ipcMain.handle('project:list', () => listProjects())

  ipcMain.handle('project:openFromPath', (_event, projectPath: string) =>
    openProjectFromPath(projectPath)
  )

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
