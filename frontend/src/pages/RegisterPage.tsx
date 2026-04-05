import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { getApiError } from '../services/api'
import { looksLikeEmail } from '../utils/validation'

export function RegisterPage() {
  const nav = useNavigate()
  const { register, isAuthenticated } = useAuth()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [name, setName] = useState('')
  const [err, setErr] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (isAuthenticated) {
      nav('/', { replace: true })
    }
  }, [isAuthenticated, nav])

  async function submit(e: React.FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErr(null)
    if (!looksLikeEmail(email)) {
      setErr('ใช้รูปแบบอีเมลที่มีโดเมน เช่น you@example.com')
      setBusy(false)
      return
    }
    try {
      await register(email.trim(), password, name.trim())
    } catch (e) {
      setErr(getApiError(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto flex max-w-md flex-col gap-6 px-4 py-16">
      <h1 className="text-2xl font-semibold text-white">Create account</h1>
      <form noValidate onSubmit={submit} className="space-y-4 rounded-xl border border-slate-800 bg-slate-900/50 p-6">
        <label className="block text-sm text-slate-400">
          Name
          <input
            required
            className="mt-1 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-white"
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
        </label>
        <label className="block text-sm text-slate-400">
          Email
          <input
            type="email"
            required
            className="mt-1 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-white"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </label>
        <label className="block text-sm text-slate-400">
          Password (min 8 chars)
          <input
            type="password"
            required
            minLength={8}
            className="mt-1 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-white"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </label>
        {err ? <p className="text-sm text-red-400">{err}</p> : null}
        <button
          type="submit"
          disabled={busy}
          className="w-full rounded-lg bg-violet-600 py-2 font-semibold text-white hover:bg-violet-500 disabled:opacity-50"
        >
          {busy ? 'Please wait…' : 'Register'}
        </button>
        <p className="text-center text-sm text-slate-500">
          Already have an account?{' '}
          <Link className="text-violet-400 hover:underline" to="/login">
            Login
          </Link>
        </p>
      </form>
    </div>
  )
}
