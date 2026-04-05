import { useEffect, useLayoutEffect, type ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import { AUTH_TOKEN_STORAGE_KEY, useAuth } from '../context/AuthContext'

export function PrivateRoute({ children }: { children: ReactNode }) {
  const nav = useNavigate()
  const { user, logout, isAuthenticated, rehydrateFromStorage } = useAuth()

  useLayoutEffect(() => {
    const stored = localStorage.getItem(AUTH_TOKEN_STORAGE_KEY)
    if (stored && !isAuthenticated) {
      rehydrateFromStorage()
    }
  }, [isAuthenticated, rehydrateFromStorage])

  useEffect(() => {
    const stored = localStorage.getItem(AUTH_TOKEN_STORAGE_KEY)
    if (!isAuthenticated && !stored) {
      nav('/login', { replace: true })
    }
  }, [isAuthenticated, nav])

  const storedToken = typeof localStorage !== 'undefined' ? localStorage.getItem(AUTH_TOKEN_STORAGE_KEY) : null
  const sessionPending = !!storedToken && !isAuthenticated

  if (!isAuthenticated && !storedToken) {
    return null
  }
  if (!user) {
    return (
      <div className="space-y-4 p-10 text-center text-slate-400">
        <p>{sessionPending ? 'กำลังเข้าสู่ระบบ…' : 'กำลังโหลด…'}</p>
        {sessionPending ? (
          <button
            type="button"
            className="text-sm text-violet-400 underline"
            onClick={() => {
              logout()
              nav('/login', { replace: true })
            }}
          >
            ยังค้าง? ล้าง session แล้วเข้าใหม่
          </button>
        ) : null}
      </div>
    )
  }

  return <>{children}</>
}
