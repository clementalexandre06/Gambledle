// src/api.ts
export type Rarity = 'common' | 'rare' | 'epic' | 'legendary' //a modif peut etre
export interface Card { id: number; name: string; rarity: Rarity; image_url: string }
export interface Me { username: string; points: number }
export type CollectionCard = Card & { quantity: number }

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export type Risk = 'low' | 'medium' | 'high'
export interface PlinkoConfig {
  rows: number; min_bet: number; max_bet: number
  multipliers: Record<Risk, number[]>
}
export interface PlinkoResult {
  path: number[]; slot: number; multiplier: number; payout: number; new_balance: number
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`/api${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })
  if (!res.ok) throw new ApiError(res.status, (await res.text()).trim() || 'Erreur')
  return res.status === 204 ? (undefined as T) : res.json()
}

const body = (data: unknown) => ({ method: 'POST', body: JSON.stringify(data) })

export const api = {
  register: (username: string, password: string) => request('/register', body({ username, password })),
  login: (username: string, password: string) => request('/login', body({ username, password })),
  logout: () => request<void>('/logout', { method: 'POST' }),
  me: () => request<Me>('/me'),
  openPack: () => request<{ card: Card; new_balance: number }>('/packs/open', { method: 'POST' }),
  cards: () => request<CollectionCard[]>('/cards'),
  plinkoConfig: () => request<PlinkoConfig>('/games/plinko/config'),
  plinko: (bet: number, risk: Risk) => request<PlinkoResult>('/games/plinko', body({ bet, risk })),
}