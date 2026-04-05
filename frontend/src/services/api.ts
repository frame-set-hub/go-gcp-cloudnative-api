import axios, { type AxiosError, type InternalAxiosRequestConfig } from 'axios'
import type { ApiError, AuthResponse, Task, TaskListResponse } from '../types'

/** Must match `AUTH_TOKEN_STORAGE_KEY` in AuthContext (avoid circular import). */
const AUTH_TOKEN_STORAGE_KEY = 'tm_jwt'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '',
  headers: { 'Content-Type': 'application/json' },
})

api.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  try {
    const token =
      typeof localStorage !== 'undefined' ? localStorage.getItem(AUTH_TOKEN_STORAGE_KEY) : null
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    } else {
      delete config.headers.Authorization
    }
  } catch {
    /* ignore */
  }
  return config
})

export function setAuthToken(token: string | null) {
  if (token) {
    api.defaults.headers.common.Authorization = `Bearer ${token}`
  } else {
    delete api.defaults.headers.common.Authorization
  }
}

export function getApiError(err: unknown): string {
  const ax = err as AxiosError<ApiError>
  const bodyMsg = ax.response?.data?.error?.message
  if (bodyMsg) return bodyMsg
  if (!ax.response && ax.code === 'ERR_NETWORK') {
    return 'Cannot reach API. Start the backend (`go run ./cmd/api` in backend/) and keep Vite dev server proxy, or check VITE_API_BASE_URL.'
  }
  if (ax.response?.status === 401) {
    return 'invalid email or password'
  }
  if (ax.message) return ax.message
  return 'Request failed'
}

export async function register(body: {
  email: string
  password: string
  name: string
}): Promise<AuthResponse> {
  const { data } = await api.post<AuthResponse>('/api/v1/auth/register', body)
  return data
}

export async function login(body: { email: string; password: string }): Promise<AuthResponse> {
  const { data } = await api.post<AuthResponse>('/api/v1/auth/login', body)
  return data
}

export async function fetchTasks(params: {
  page?: number
  limit?: number
  status?: string
  cursor?: string
}): Promise<TaskListResponse> {
  const { data } = await api.get<TaskListResponse>('/api/v1/tasks', { params })
  return data
}

export async function createTask(body: {
  title: string
  description?: string
  priority?: string
  dueDate?: string | null
}): Promise<Task> {
  const { data } = await api.post<Task>('/api/v1/tasks', body)
  return data
}

export async function patchTaskStatus(id: string, status: string): Promise<Task> {
  const { data } = await api.patch<Task>(`/api/v1/tasks/${id}/status`, { status })
  return data
}

export async function deleteTask(id: string): Promise<void> {
  await api.delete(`/api/v1/tasks/${id}`)
}

export async function publishDemo(message: string): Promise<{
  status: string
  messageId: string
  topic: string
}> {
  const { data } = await api.post('/api/v1/events/publish', { message })
  return data
}
