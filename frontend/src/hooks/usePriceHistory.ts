'use client'

import { useState, useEffect } from 'react'
import { api } from '@/lib/api'
import type { PriceHistory } from '@/lib/types'

export function usePriceHistory(symbol: string) {
  const [history, setHistory] = useState<PriceHistory[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!symbol) return
    setLoading(true)
    setError(null)
    api
      .history(symbol)
      .then(setHistory)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false))
  }, [symbol])

  return { history, loading, error }
}
