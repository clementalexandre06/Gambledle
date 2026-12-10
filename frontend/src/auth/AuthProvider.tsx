// src/auth/AuthProvider.tsx
import { useCallback, useEffect, useState, type ReactNode } from 'react'
import { api, type Me } from '../api'
import { AuthContext } from './context'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<Me | null>(null)
  const [loading, setLoading] = useState(true)

  const refresh = useCallback(async () => {
    try { setUser(await api.me()) } catch { setUser(null) } finally { setLoading(false) }
  }, [])

  useEffect(() => { void refresh() }, [refresh])

  const setPoints = (points: number) => setUser((u) => (u ? { ...u, points } : u))
  const logout = async () => { await api.logout(); setUser(null) }

  return <AuthContext value={{ user, loading, refresh, setPoints, logout }}>{children}</AuthContext>
}