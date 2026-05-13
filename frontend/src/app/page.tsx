'use client'

import { useEffect } from 'react'
import { useWebSocket } from '@/hooks/useWebSocket'
import { usePriceStore } from '@/store/priceStore'
import { api } from '@/lib/api'
import { PriceGrid } from '@/components/PriceGrid'
import { AlertList } from '@/components/AlertList'
import { StatsBar } from '@/components/StatsBar'
import { ConnectionStatus } from '@/components/ConnectionStatus'

export default function HomePage() {
  const { setPrices, setAlerts, setStats } = usePriceStore()

  // Mount WS at root — single connection for the whole app
  useWebSocket()

  // Initial hydration from REST before WS delivers first message
  useEffect(() => {
    api.prices().then(setPrices).catch(console.error)
    api.alerts().then(setAlerts).catch(console.error)
    api.stats().then((s) => { if ('topGainer' in s) setStats(s) }).catch(console.error)
  }, [setPrices, setAlerts, setStats])

  return (
    <main className="min-h-screen bg-gray-950 text-white">
      <header className="border-b border-gray-800 px-6 py-4">
        <div className="max-w-7xl mx-auto flex items-center justify-between">
          <div>
            <h1 className="text-xl font-bold tracking-tight">CoinWatch</h1>
            <p className="text-xs text-gray-400 mt-0.5">Real-time crypto prices via Go fan-out</p>
          </div>
          <ConnectionStatus />
        </div>
      </header>

      <div className="max-w-7xl mx-auto px-6 py-6 space-y-8">
        {/* Stats bar */}
        <section>
          <StatsBar />
        </section>

        {/* Price grid */}
        <section>
          <h2 className="text-sm font-medium text-gray-400 uppercase tracking-wide mb-4">
            Live Prices <span className="text-gray-600 normal-case">(click card for 24h chart)</span>
          </h2>
          <PriceGrid />
        </section>

        {/* Alert feed */}
        <section>
          <h2 className="text-sm font-medium text-gray-400 uppercase tracking-wide mb-4">
            Price Alerts <span className="text-gray-600 normal-case">(&gt;5% moves)</span>
          </h2>
          <AlertList />
        </section>
      </div>
    </main>
  )
}
