import type { Task, TaskStatus } from '../types'
import { TaskCard } from './TaskCard'

export function TaskList(props: {
  tasks: Task[]
  loading: boolean
  page: number
  totalPages: number
  nextCursor?: string
  onPrev: () => void
  onNext: () => void
  onNextCursor: () => void
  onStatus: (id: string, s: TaskStatus) => void
  onDelete: (id: string) => void
}) {
  if (props.loading && props.tasks.length === 0) {
    return <p className="text-slate-400">Loading tasks…</p>
  }
  if (!props.loading && props.tasks.length === 0) {
    return <p className="text-slate-400">No tasks yet — create one above.</p>
  }
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center gap-2">
        <button
          type="button"
          disabled={props.page <= 1 || props.loading}
          onClick={props.onPrev}
          className="rounded-lg bg-slate-800 px-3 py-1.5 text-sm disabled:opacity-40"
        >
          Previous page
        </button>
        <button
          type="button"
          disabled={props.page >= props.totalPages || props.loading}
          onClick={props.onNext}
          className="rounded-lg bg-slate-800 px-3 py-1.5 text-sm disabled:opacity-40"
        >
          Next page (offset)
        </button>
        {props.nextCursor ? (
          <button
            type="button"
            disabled={props.loading}
            onClick={props.onNextCursor}
            className="rounded-lg bg-emerald-900/50 px-3 py-1.5 text-sm text-emerald-200 ring-1 ring-emerald-700/50"
          >
            Next (cursor)
          </button>
        ) : null}
        <span className="text-xs text-slate-500">
          Page {props.page} / {props.totalPages}
        </span>
      </div>
      <div className="grid gap-3 md:grid-cols-2">
        {props.tasks.map((t) => (
          <TaskCard key={t.id} task={t} onStatus={props.onStatus} onDelete={props.onDelete} />
        ))}
      </div>
    </div>
  )
}
