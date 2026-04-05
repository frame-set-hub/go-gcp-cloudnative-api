import type { Task, TaskStatus } from '../types'

const statusLabel: Record<TaskStatus, string> = {
  todo: 'To do',
  in_progress: 'In progress',
  done: 'Done',
}

export function TaskCard(props: {
  task: Task
  onStatus: (id: string, s: TaskStatus) => void
  onDelete: (id: string) => void
}) {
  const { task } = props
  return (
    <article className="rounded-xl border border-slate-800 bg-slate-900/60 p-4 text-left shadow-lg shadow-black/20">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <h3 className="text-lg font-semibold text-white">{task.title}</h3>
        <span className="rounded-full bg-violet-500/15 px-2 py-0.5 text-xs text-violet-300">{task.priority}</span>
      </div>
      {task.description ? <p className="mt-2 text-sm text-slate-400">{task.description}</p> : null}
      <p className="mt-2 text-xs text-slate-500">
        {statusLabel[task.status]} · updated {new Date(task.updatedAt).toLocaleString()}
      </p>
      <div className="mt-4 flex flex-wrap gap-2">
        {(['todo', 'in_progress', 'done'] as TaskStatus[]).map((s) => (
          <button
            key={s}
            type="button"
            disabled={task.status === s}
            onClick={() => props.onStatus(task.id, s)}
            className="rounded-lg bg-slate-800 px-3 py-1.5 text-xs font-medium text-slate-200 disabled:opacity-40 hover:bg-slate-700"
          >
            {statusLabel[s]}
          </button>
        ))}
        <button
          type="button"
          onClick={() => props.onDelete(task.id)}
          className="ml-auto rounded-lg border border-red-500/40 px-3 py-1.5 text-xs text-red-300 hover:bg-red-950/50"
        >
          Delete
        </button>
      </div>
    </article>
  )
}
