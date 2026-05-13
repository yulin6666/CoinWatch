import { API_URL } from './constants'
import type { PriceUpdate, Alert, MarketStats, PriceHistory } from './types'

async function get<T>(path: string): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, { cache: 'no-store' })
  if (!res.ok) throw new Error(`${path}: ${res.status}`)
  return res.json()
}

export const api = {
  prices: () => get<PriceUpdate[]>('/api/prices'),
  alerts: () => get<Alert[]>('/api/alerts'),
  stats: () => get<MarketStats>('/api/stats'),
  history: (symbol: string) => get<PriceHistory[]>(`/api/history/${symbol}`),
}
