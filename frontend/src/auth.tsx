import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { api, getToken, setToken, setUnauthorizedHandler, type User } from './api'

interface AuthState {
  user: User | null
  loading: boolean
  login: (email: string, password: string) => Promise<void>
  logout: () => void
  refresh: () => Promise<void>
}
const Ctx = createContext<AuthState>(null as never)
export const useAuth = () => useContext(Ctx)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(!!getToken())

  const logout = useCallback(() => { setToken(null); setUser(null) }, [])
  const refresh = useCallback(async () => { setUser(await api.me()) }, [])

  useEffect(() => {
    setUnauthorizedHandler(logout)
    if (getToken()) api.me().then(setUser).catch(logout).finally(() => setLoading(false))
  }, [logout])

  const login = async (email: string, password: string) => {
    const r = await api.login(email, password)
    setToken(r.token)
    setUser(r.user)
  }
  return <Ctx.Provider value={{ user, loading, login, logout, refresh }}>{children}</Ctx.Provider>
}

export const isStaff = (u: User | null) => u?.role === 'ADMIN' || u?.role === 'SUPPORT'
