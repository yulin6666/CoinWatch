'use client'

import { usePriceStore } from '@/store/priceStore'
import { SYMBOLS } from '@/lib/constants'
import { PriceCard } from './PriceCard'

export function PriceGrid() {
  const prices = usePriceStore((s) => s.prices)

  return (
    <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-4">
      {SYMBOLS.map((symbol) => {
        const price = prices[symbol]
        if (!price) {
          return (
            <div key={symbol} className="price-card animate-pulse">
              <div className="h-4 bg-gray-700 rounded w-16 mb-2" />
              <div className="h-8 bg-gray-700 rounded w-24 mb-3" />
              <div className="h-3 bg-gray-700 rounded w-full" />
            </div>
          )
        }
        return <PriceCard key={symbol} price={price} />
      })}
    </div>
  )
}
