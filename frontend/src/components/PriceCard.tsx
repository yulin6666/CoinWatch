'use client'

import { useState } from 'react'
import type { PriceUpdate } from '@/lib/types'
import { COIN_NAMES } from '@/lib/constants'
import { PriceChart } from './PriceChart'

interface PriceCardProps {
  price: PriceUpdate
}

export function PriceCard({ price }: PriceCardProps) {
  const [showChart, setShowChart] = useState(false)
  const isPositive = price.change24h >= 0
  const name = COIN_NAMES[price.symbol] ?? price.symbol

  const formatPrice = (p: number) => {
    if (p >= 1000) return p.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
    if (p >= 1) return p.toFixed(4)
    return p.toFixed(6)
  }

  return (
    <div className="price-card" onClick={() => setShowChart((v) => !v)}>
      <div className="flex justify-between items-start mb-3">
        <div>
          <p className="text-xs text-gray-400 uppercase tracking-wide">{price.symbol.replace('USDT', '')}</p>
          <p className="text-sm text-gray-300">{name}</p>
        </div>
        <span
          className={`text-sm font-medium px-2 py-0.5 rounded ${
            isPositive ? 'bg-green-900/40 text-green-400' : 'bg-red-900/40 text-red-400'
          }`}
        >
          {isPositive ? '+' : ''}{price.change24h.toFixed(2)}%
        </span>
      </div>

      <p className="text-2xl font-bold text-white mb-3">
        ${formatPrice(price.price)}
      </p>

      <div className="grid grid-cols-2 gap-x-4 text-xs text-gray-400">
        <span>H: ${formatPrice(price.high24h)}</span>
        <span>L: ${formatPrice(price.low24h)}</span>
        <span className="col-span-2 mt-1">
          Vol: {(price.volume / 1e6).toFixed(2)}M
        </span>
      </div>

      {showChart && (
        <div className="mt-4" onClick={(e) => e.stopPropagation()}>
          <PriceChart symbol={price.symbol} />
        </div>
      )}
    </div>
  )
}
