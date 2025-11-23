import type { Metadata } from 'next';
import './globals.css';

export const metadata: Metadata = {
  title: 'むすびえ物資支援選定ツール',
  description: '物資支援の応募管理・抽選システム',
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="ja">
      <body className="min-h-screen bg-background font-sans antialiased">
        {children}
      </body>
    </html>
  );
}
