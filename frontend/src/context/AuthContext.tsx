import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from 'react'
import type { User } from '../types'
import * as api from '../services/api'

export const AUTH_TOKEN_STORAGE_KEY = 'tm_jwt'
export const AUTH_USER_STORAGE_KEY = 'tm_user'

const TOKEN_KEY = AUTH_TOKEN_STORAGE_KEY
const USER_KEY = AUTH_USER_STORAGE_KEY

type AuthState = {
  token: string | null
  user: User | null
  isAuthenticated: boolean
  login: (email: string, password: string) => Promise<void>
  register: (email: string, password: string, name: string) => Promise<void>
  logout: () => void
  rehydrateFromStorage: () => void
}

const AuthContext = createContext<AuthState | null>(null)

function parseUserFromJWT(jwt: string): User | null {
  try {
    const part = jwt.split('.')[1]
    if (!part) return null
    const json = atob(part.replace(/-/g, '+').replace(/_/g, '/'))
    const c = JSON.parse(json) as { sub?: string; email?: string }
    if (!c.sub) return null
    return {
      id: c.sub,
      email: c.email ?? '',
      name: (c.email ?? 'User').split('@')[0] || 'User',
      createdAt: new Date().toISOString(),
    }
  } catch {
    return null
  }
}

function loadStored(): { token: string | null; user: User | null } {
  const token = localStorage.getItem(TOKEN_KEY)
  let user: User | null = null
  const raw = localStorage.getItem(USER_KEY)
  if (raw) {
    try {
      user = JSON.parse(raw) as User
    } catch {
      user = null
    }
  }
  if (token && !user) {
    user = parseUserFromJWT(token)
  }
  if (token && !user) {
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
    api.setAuthToken(null)
    return { token: null, user: null }
  }
  if (token) api.setAuthToken(token)
  return { token, user }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const initial = useMemo(() => loadStored(), [])
  const [token, setToken] = useState<string | null>(initial.token)
  const [user, setUser] = useState<User | null>(initial.user)

  const login = useCallback(async (email: string, password: string) => {
    const res = await api.login({ email, password })
    localStorage.setItem(TOKEN_KEY, res.token)
    localStorage.setItem(USER_KEY, JSON.stringify(res.user))
    api.setAuthToken(res.token)
    setToken(res.token)
    setUser(res.user)
  }, [])

  const register = useCallback(async (email: string, password: string, name: string) => {
    const res = await api.register({ email, password, name })
    localStorage.setItem(TOKEN_KEY, res.token)
    localStorage.setItem(USER_KEY, JSON.stringify(res.user))
    api.setAuthToken(res.token)
    setToken(res.token)
    setUser(res.user)
  }, [])

  const logout = useCallback(() => {
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
    api.setAuthToken(null)
    setToken(null)
    setUser(null)
  }, [])

  const rehydrateFromStorage = useCallback(() => {
    const s = loadStored()
    setToken(s.token)
    setUser(s.user)
  }, [])

  const value: AuthState = {
    token,
    user,
    isAuthenticated: !!token,
    login,
    register,
    logout,
    rehydrateFromStorage,
  }

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
