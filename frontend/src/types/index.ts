export type TaskStatus = 'todo' | 'in_progress' | 'done'
export type TaskPriority = 'low' | 'medium' | 'high' | 'urgent'

export interface User {
  id: string
  email: string
  name: string
  createdAt: string
}

export interface Task {
  id: string
  title: string
  description: string
  status: TaskStatus
  priority: TaskPriority
  dueDate?: string | null
  createdAt: string
  updatedAt: string
}

export interface AuthResponse {
  token: string
  user: User
}

export interface TaskListResponse {
  data: Task[]
  pagination: {
    page: number
    limit: number
    total: number
    totalPages: number
    nextCursor?: string
  }
}

export interface ApiError {
  error: { code: string; message: string }
}
