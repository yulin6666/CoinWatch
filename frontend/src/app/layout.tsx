import type { Metadata } from 'next'
import './globals.css'

export const metadata: Metadata = {
  title: 'CoinWatch — Live Crypto Prices',
  description: 'Real-time cryptocurrency price monitoring powered by Go concurrency',
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  )
}
