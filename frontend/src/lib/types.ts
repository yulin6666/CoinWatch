export interface PriceUpdate {
  symbol: string
  price: number
  change24h: number
  high24h: number
  low24h: number
  volume: number
  updatedAt: string
}

export interface Alert {
  id: number
  symbol: string
  oldPrice: number
  newPrice: number
  change: number
  createdAt: string
}

export interface MarketStats {
  topGainer: string
  topGainerPct: number
  topLoser: string
  topLoserPct: number
  updatedAt: string
}

export interface PriceHistory {
  symbol: string
  price: number
  change24h: number
  recordedAt: string
}

export type WSMessageType = 'price' | 'alert' | 'stats' | 'connected'

export interface WSMessage {
  type: WSMessageType
  data: PriceUpdate | Alert | MarketStats
}
