// src/api.ts
export type CollectionCard = Card & { quantity: number }

export type Rarity = 'common' | 'uncommon' | 'rare' | 'epic' | 'legendary'
export type Category = 'constellation' | 'moon' | 'planet' | 'star'
export interface Card { id: number; name: string; rarity: Rarity; category: Category; image_url: string }
export interface Me { username: string; points: number; can_claim_daily: boolean }
export interface PackInfo { id: string; name: string; price: number }

export type RouletteBetType = 'straight' | 'red' | 'black' | 'even' | 'odd' | 'low' | 'high' | 'dozen' | 'column'
export interface RouletteBet { type: RouletteBetType; value: number; amount: number }
export interface RouletteResult { number: number; color: 'red' | 'black' | 'green'; payout: number; new_balance: number }

export interface PylState {
  active: boolean; bet: number; step: number; multiplier: number; payout: number
  status?: 'safe' | 'crashed' | 'cashed_out'
  new_balance?: number
  min_bet: number; max_bet: number; multipliers: number[]
}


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
  if (!res.ok) throw new ApiError(res.status, (await res.text()).trim() || 'Error')
  return res.status === 204 ? (undefined as T) : res.json()
}

const body = (data: unknown) => ({ method: 'POST', body: JSON.stringify(data) })

export const api = {
  register: (username: string, password: string) => request('/register', body({ username, password })),
  login: (username: string, password: string) => request('/login', body({ username, password })),
  logout: () => request<void>('/logout', { method: 'POST' }),
  me: () => request<Me>('/me'),
  daily: () => request<{ points: number }>('/daily', { method: 'POST' }),
  packs: () => request<PackInfo[]>('/packs'),
  openPack: (pack: string) => request<{ card: Card; new_balance: number }>('/packs/open', body({ pack })),
  cards: () => request<CollectionCard[]>('/cards'),
  plinkoConfig: () => request<PlinkoConfig>('/games/plinko/config'),
  plinko: (bet: number, risk: Risk) => request<PlinkoResult>('/games/plinko', body({ bet, risk })),
  roulette: (bets: RouletteBet[]) => request<RouletteResult>('/games/roulette', body({ bets })),
  pylState: () => request<PylState>('/games/pyl'),
  pylStart: (bet: number) => request<PylState>('/games/pyl/start', body({ bet })),
  pylAdvance: () => request<PylState>('/games/pyl/advance', { method: 'POST' }),
  pylCashout: () => request<PylState>('/games/pyl/cashout', { method: 'POST' }),
}