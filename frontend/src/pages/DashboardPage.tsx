import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { PrivateRoute } from '../components/PrivateRoute'
import { PubSubDemo } from '../components/PubSubDemo'
import { TaskForm } from '../components/TaskForm'
import { TaskList } from '../components/TaskList'
import { useAuth } from '../context/AuthContext'
import { useTasks } from '../hooks/useTasks'

function DashboardContent() {
  const nav = useNavigate()
  const { user, logout, isAuthenticated } = useAuth()
  const tasks = useTasks()
  const [cursorMode, setCursorMode] = useState<string | undefined>(undefined)

  useEffect(() => {
    if (isAuthenticated && user) {
      void tasks.refresh(1)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isAuthenticated, user])

  if (!user) {
    return null
  }

  return (
    <div className="mx-auto max-w-5xl px-4 py-10">
      <header className="mb-8 flex flex-wrap items-center justify-between gap-4 border-b border-slate-800 pb-6">
        <div>
          <p className="text-sm text-slate-500">Task Management POC</p>
          <h1 className="text-2xl font-semibold text-white">Welcome, {user.name}</h1>
        </div>
        <button
          type="button"
          onClick={() => {
            logout()
            nav('/login')
          }}
          className="rounded-lg border border-slate-700 px-4 py-2 text-sm text-slate-300 hover:bg-slate-900"
        >
          Log out
        </button>
      </header>

      <div className="grid gap-8 lg:grid-cols-3">
        <div className="space-y-6 lg:col-span-2">
          {tasks.error ? <p className="text-sm text-red-400">{tasks.error}</p> : null}
          <TaskList
            tasks={tasks.tasks}
            loading={tasks.loading}
            page={tasks.page}
            totalPages={tasks.totalPages}
            nextCursor={tasks.nextCursor}
            onPrev={() => {
              setCursorMode(undefined)
              const p = Math.max(1, tasks.page - 1)
              void tasks.refresh(p)
            }}
            onNext={() => {
              setCursorMode(undefined)
              const p = Math.min(tasks.totalPages, tasks.page + 1)
              void tasks.refresh(p)
            }}
            onNextCursor={() => {
              if (!tasks.nextCursor) return
              setCursorMode(tasks.nextCursor)
              void tasks.refresh(1, tasks.nextCursor)
            }}
            onStatus={(id, s) => void tasks.setStatus(id, s)}
            onDelete={(id) => void tasks.remove(id)}
          />
        </div>
        <div className="space-y-6">
          <TaskForm onCreate={tasks.create} />
          <PubSubDemo />
          {cursorMode ? (
            <p className="text-xs text-slate-500">Last load used cursor pagination. Offset buttons reset to page mode.</p>
          ) : null}
        </div>
      </div>
    </div>
  )
}

export function DashboardPage() {
  return (
    <PrivateRoute>
      <DashboardContent />
    </PrivateRoute>
  )
}
