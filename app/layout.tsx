import type { Metadata } from 'next'
import './globals.css'

export const metadata: Metadata = {
  title: 'Musubie-net',
  description: 'Musubie-net プロトタイプ',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="ja">
      <body>{children}</body>
    </html>
  )
}
