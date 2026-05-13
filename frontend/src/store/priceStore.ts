import { create } from 'zustand'
import type { PriceUpdate, Alert, MarketStats } from '@/lib/types'

interface PriceState {
  prices: Record<string, PriceUpdate>
  alerts: Alert[]
  stats: MarketStats | null
  connected: boolean

  setPrices: (prices: PriceUpdate[]) => void
  updatePrice: (p: PriceUpdate) => void
  addAlert: (a: Alert) => void
  setAlerts: (alerts: Alert[]) => void
  setStats: (s: MarketStats) => void
  setConnected: (v: boolean) => void
}

export const usePriceStore = create<PriceState>((set) => ({
  prices: {},
  alerts: [],
  stats: null,
  connected: false,

  setPrices: (prices) =>
    set({ prices: Object.fromEntries(prices.map((p) => [p.symbol, p])) }),

  updatePrice: (p) =>
    set((state) => ({ prices: { ...state.prices, [p.symbol]: p } })),

  addAlert: (a) =>
    set((state) => ({ alerts: [a, ...state.alerts].slice(0, 50) })),

  setAlerts: (alerts) => set({ alerts }),

  setStats: (s) => set({ stats: s }),

  setConnected: (v) => set({ connected: v }),
}))
