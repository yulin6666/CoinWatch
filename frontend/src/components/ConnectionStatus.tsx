'use client'

import { usePriceStore } from '@/store/priceStore'

export function ConnectionStatus() {
  const connected = usePriceStore((s) => s.connected)
  return (
    <div className="flex items-center gap-2 text-sm">
      <span
        className={`inline-block w-2 h-2 rounded-full ${
          connected ? 'bg-green-400' : 'bg-red-400'
        }`}
      />
      <span className={connected ? 'text-green-400' : 'text-red-400'}>
        {connected ? 'Live' : 'Reconnecting…'}
      </span>
    </div>
  )
}
