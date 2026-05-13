'use client'

import { usePriceStore } from '@/store/priceStore'
import { COIN_NAMES } from '@/lib/constants'

export function StatsBar() {
  const stats = usePriceStore((s) => s.stats)

  if (!stats || stats.topGainerPct == null) {
    return (
      <div className="stats-bar">
        <span className="text-gray-500 text-sm">Loading market stats…</span>
      </div>
    )
  }

  const gainerName = COIN_NAMES[stats.topGainer] ?? stats.topGainer
  const loserName = COIN_NAMES[stats.topLoser] ?? stats.topLoser

  return (
    <div className="stats-bar">
      <div className="flex items-center gap-2">
        <span className="text-gray-400 text-xs uppercase tracking-wide">Top Gainer</span>
        <span className="font-semibold text-green-400">{gainerName}</span>
        <span className="text-green-400 text-sm">+{stats.topGainerPct.toFixed(2)}%</span>
      </div>
      <div className="w-px h-4 bg-gray-700" />
      <div className="flex items-center gap-2">
        <span className="text-gray-400 text-xs uppercase tracking-wide">Top Loser</span>
        <span className="font-semibold text-red-400">{loserName}</span>
        <span className="text-red-400 text-sm">{stats.topLoserPct.toFixed(2)}%</span>
      </div>
    </div>
  )
}
