import { useCallback, useState } from 'react'
import type { Task } from '../types'
import * as api from '../services/api'

export function useTasks() {
  const [tasks, setTasks] = useState<Task[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [page, setPage] = useState(1)
  const [totalPages, setTotalPages] = useState(1)
  const [nextCursor, setNextCursor] = useState<string | undefined>(undefined)

  const refresh = useCallback(async (p = 1, cursor?: string) => {
    setLoading(true)
    setError(null)
    try {
      const res = await api.fetchTasks({
        page: p,
        limit: 10,
        cursor: cursor || undefined,
      })
      setTasks(res.data)
      setPage(res.pagination.page)
      setTotalPages(Math.max(1, res.pagination.totalPages))
      setNextCursor(res.pagination.nextCursor)
    } catch (e) {
      setError(api.getApiError(e))
    } finally {
      setLoading(false)
    }
  }, [])

  const create = useCallback(async (title: string, description: string, priority: string) => {
    await api.createTask({ title, description, priority })
    await refresh(1)
  }, [refresh])

  const setStatus = useCallback(
    async (id: string, status: string) => {
      await api.patchTaskStatus(id, status)
      await refresh(1)
    },
    [refresh],
  )

  const remove = useCallback(
    async (id: string) => {
      await api.deleteTask(id)
      await refresh(1)
    },
    [refresh],
  )

  return {
    tasks,
    loading,
    error,
    page,
    totalPages,
    nextCursor,
    refresh,
    create,
    setStatus,
    remove,
    setPage,
  }
}
