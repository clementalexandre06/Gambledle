// src/auth/context.ts
import { createContext, useContext } from 'react'
import type { Me } from '../api'

export interface AuthState {
  user: Me | null
  loading: boolean
  refresh: () => Promise<void>
  setPoints: (points: number) => void
  logout: () => Promise<void>
}
export const AuthContext = createContext<AuthState | null>(null)

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth doit être utilisé dans <AuthProvider>')
  return ctx
}

