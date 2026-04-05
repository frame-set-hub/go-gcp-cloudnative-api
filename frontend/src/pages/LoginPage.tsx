import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { getApiError } from '../services/api'
import { looksLikeEmail } from '../utils/validation'

export function LoginPage() {
  const nav = useNavigate()
  const { login, isAuthenticated } = useAuth()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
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
      setErr('ใช้รูปแบบอีเมลที่มีโดเมน เช่น you@example.com (admin@admin อาจถูกเบราว์เซอร์บล็อกหรือไม่ถูกต้อง)')
      setBusy(false)
      return
    }
    try {
      await login(email.trim(), password)
    } catch (e) {
      setErr(getApiError(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto flex max-w-md flex-col gap-6 px-4 py-16">
      <h1 className="text-2xl font-semibold text-white">Sign in</h1>
      <p className="-mt-2 text-sm text-slate-500">
        ยังไม่มีบัญชีในระบบนี้ — ต้อง{' '}
        <Link className="text-violet-400 hover:underline" to="/register">
          สมัคร (Register)
        </Link>{' '}
        ก่อนครั้งแรก ไม่มี user admin เริ่มต้น
      </p>
      <form noValidate onSubmit={submit} className="space-y-4 rounded-xl border border-slate-800 bg-slate-900/50 p-6">
        <label className="block text-sm text-slate-400">
          Email
          <input
            type="email"
            autoComplete="email"
            required
            className="mt-1 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-white"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </label>
        <label className="block text-sm text-slate-400">
          Password
          <input
            type="password"
            required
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
          {busy ? 'Please wait…' : 'Login'}
        </button>
        <p className="text-center text-sm text-slate-500">
          No account?{' '}
          <Link className="text-violet-400 hover:underline" to="/register">
            Register
          </Link>
        </p>
      </form>
    </div>
  )
}
