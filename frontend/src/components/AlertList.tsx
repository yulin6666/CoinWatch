'use client'

import { usePriceStore } from '@/store/priceStore'
import { COIN_NAMES } from '@/lib/constants'

export function AlertList() {
  const alerts = usePriceStore((s) => s.alerts)

  if (alerts.length === 0) {
    return (
      <div className="text-gray-500 text-sm text-center py-8">
        No alerts yet — watching for &gt;5% moves…
      </div>
    )
  }

  return (
    <div className="space-y-2 max-h-80 overflow-y-auto pr-1">
      {alerts.map((alert) => {
        const isUp = alert.change > 0
        const name = COIN_NAMES[alert.symbol] ?? alert.symbol
        return (
          <div
            key={alert.id}
            className={`flex items-center justify-between px-3 py-2 rounded-lg text-sm border ${
              isUp
                ? 'bg-green-900/20 border-green-800/40 text-green-300'
                : 'bg-red-900/20 border-red-800/40 text-red-300'
            }`}
          >
            <div className="flex items-center gap-2">
              <span className="font-semibold">{name}</span>
              <span className="text-xs text-gray-400">
                ${alert.oldPrice.toFixed(4)} → ${alert.newPrice.toFixed(4)}
              </span>
            </div>
            <div className="flex items-center gap-2">
              <span className="font-bold">
                {isUp ? '+' : ''}{alert.change.toFixed(2)}%
              </span>
              <span className="text-xs text-gray-500">
                {new Date(alert.createdAt).toLocaleTimeString()}
              </span>
            </div>
          </div>
        )
      })}
    </div>
  )
}
