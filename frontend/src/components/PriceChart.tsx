'use client'

import {
  ResponsiveContainer,
  AreaChart,
  Area,
  XAxis,
  YAxis,
  Tooltip,
  CartesianGrid,
} from 'recharts'
import { usePriceHistory } from '@/hooks/usePriceHistory'

interface PriceChartProps {
  symbol: string
}

export function PriceChart({ symbol }: PriceChartProps) {
  const { history, loading, error } = usePriceHistory(symbol)

  if (loading) return <div className="h-32 flex items-center justify-center text-gray-500 text-sm">Loading chart…</div>
  if (error) return <div className="h-32 flex items-center justify-center text-red-400 text-sm">Chart unavailable</div>
  if (history.length === 0) return <div className="h-32 flex items-center justify-center text-gray-500 text-sm">No history yet</div>

  const data = history.map((h) => ({
    time: new Date(h.recordedAt).toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit' }),
    price: h.price,
  }))

  const prices = data.map((d) => d.price)
  const min = Math.min(...prices)
  const max = Math.max(...prices)
  const isUp = prices[prices.length - 1] >= prices[0]

  return (
    <div className="h-32">
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data} margin={{ top: 4, right: 4, bottom: 0, left: 0 }}>
          <defs>
            <linearGradient id={`grad-${symbol}`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="5%" stopColor={isUp ? '#4ade80' : '#f87171'} stopOpacity={0.3} />
              <stop offset="95%" stopColor={isUp ? '#4ade80' : '#f87171'} stopOpacity={0} />
            </linearGradient>
          </defs>
          <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
          <XAxis dataKey="time" tick={{ fontSize: 9, fill: '#9ca3af' }} interval="preserveStartEnd" />
          <YAxis
            domain={[min * 0.999, max * 1.001]}
            tick={{ fontSize: 9, fill: '#9ca3af' }}
            width={60}
            tickFormatter={(v) => v.toFixed(2)}
          />
          <Tooltip
            contentStyle={{ background: '#1f2937', border: '1px solid #374151', borderRadius: 6, fontSize: 11 }}
            labelStyle={{ color: '#9ca3af' }}
            itemStyle={{ color: isUp ? '#4ade80' : '#f87171' }}
            formatter={(v: number) => [`$${v.toFixed(4)}`, 'Price']}
          />
          <Area
            type="monotone"
            dataKey="price"
            stroke={isUp ? '#4ade80' : '#f87171'}
            strokeWidth={1.5}
            fill={`url(#grad-${symbol})`}
            dot={false}
          />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  )
}
