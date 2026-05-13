'use client'

import { useEffect, useRef } from 'react'
import { WS_URL } from '@/lib/constants'
import { usePriceStore } from '@/store/priceStore'
import type { WSMessage, PriceUpdate, Alert, MarketStats } from '@/lib/types'

const RECONNECT_DELAY = 3000

export function useWebSocket() {
  const { updatePrice, addAlert, setStats, setConnected } = usePriceStore()
  const wsRef = useRef<WebSocket | null>(null)
  const reconnectTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const unmounted = useRef(false)

  useEffect(() => {
    unmounted.current = false

    function connect() {
      if (unmounted.current) return

      const ws = new WebSocket(WS_URL)
      wsRef.current = ws

      ws.onopen = () => {
        setConnected(true)
        if (reconnectTimer.current) {
          clearTimeout(reconnectTimer.current)
          reconnectTimer.current = null
        }
      }

      ws.onmessage = (event) => {
        try {
          const msg: WSMessage = JSON.parse(event.data)
          switch (msg.type) {
            case 'price':
              updatePrice(msg.data as PriceUpdate)
              break
            case 'alert':
              addAlert(msg.data as Alert)
              break
            case 'stats':
              setStats(msg.data as MarketStats)
              break
          }
        } catch {
          // ignore malformed messages
        }
      }

      ws.onclose = () => {
        setConnected(false)
        if (!unmounted.current) {
          reconnectTimer.current = setTimeout(connect, RECONNECT_DELAY)
        }
      }

      ws.onerror = () => {
        ws.close()
      }
    }

    connect()

    return () => {
      unmounted.current = true
      if (reconnectTimer.current) clearTimeout(reconnectTimer.current)
      wsRef.current?.close()
    }
  }, [updatePrice, addAlert, setStats, setConnected])
}
