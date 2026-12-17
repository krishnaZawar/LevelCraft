// Editor-backend project lifecycle. The backend owns the active project and
// the on-disk layout; the UI only supplies paths/names and mirrors open state.

function editorBackendBaseUrl(): string {
  return window.api?.backend.getBaseUrl() ?? 'http://localhost:3000'
}

const BACKEND_UNREACHABLE_MESSAGE =
  "Couldn't reach the LevelCraft backend. It may have stopped running."

interface MessageResponse {
  message: string
}

interface ErrorResponse {
  success: false
  message: string
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch(`${editorBackendBaseUrl()}${path}`, {
      method,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body)
    })
  } catch {
    throw new Error(BACKEND_UNREACHABLE_MESSAGE)
  }
  const data: unknown = await res.json()
  if (!res.ok) {
    throw new Error((data as ErrorResponse).message ?? 'Request failed')
  }
  return data as T
}

export function createProject(path: string, name: string): Promise<MessageResponse> {
  return request<MessageResponse>('POST', '/project/create', { path, name })
}

export function loadProject(path: string): Promise<MessageResponse> {
  return request<MessageResponse>('POST', '/project/load', { path })
}

export function closeProject(): Promise<MessageResponse> {
  return request<MessageResponse>('POST', '/project/close')
}

export function prepareProjectRun(path: string, name: string): Promise<MessageResponse> {
  return request<MessageResponse>('POST', '/project/prepare-run', { path, name })
}

export function deleteProject(path: string): Promise<MessageResponse> {
  return request<MessageResponse>('DELETE', '/project/delete', { path })
}

// Matches utils/projectmanager validateProjectName.
export const PROJECT_NAME_PATTERN = /^[A-Za-z][A-Za-z0-9._-]{0,254}$/

export function isValidProjectName(name: string): boolean {
  return PROJECT_NAME_PATTERN.test(name.trim())
}
