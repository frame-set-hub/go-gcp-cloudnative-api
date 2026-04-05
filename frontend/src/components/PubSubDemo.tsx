import { useState } from 'react'
import * as api from '../services/api'

export function PubSubDemo() {
  const [msg, setMsg] = useState('Hello from the frontend!')
  const [result, setResult] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function publish() {
    setBusy(true)
    setResult(null)
    try {
      const r = await api.publishDemo(msg)
      setResult(`Published to ${r.topic}, messageId=${r.messageId}`)
    } catch (e) {
      setResult(api.getApiError(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="rounded-xl border border-dashed border-amber-500/40 bg-amber-950/20 p-4 text-left">
      <h2 className="text-base font-semibold text-amber-100">Pub/Sub demo</h2>
      <p className="mt-1 text-xs text-amber-200/80">
        Publish a test event to the same topic as task events. Watch backend logs for subscriber output.
      </p>
      <input
        className="mt-3 w-full rounded-lg border border-amber-900/60 bg-slate-950 px-3 py-2 text-sm"
        value={msg}
        onChange={(e) => setMsg(e.target.value)}
      />
      <button
        type="button"
        disabled={busy}
        onClick={publish}
        className="mt-3 rounded-lg bg-amber-600 px-4 py-2 text-sm font-semibold text-slate-950 hover:bg-amber-500 disabled:opacity-50"
      >
        {busy ? 'Publishing…' : 'Publish test message'}
      </button>
      {result ? <p className="mt-2 text-sm text-amber-100/90">{result}</p> : null}
    </div>
  )
}
