import Link from 'next/link';

export default function Home() {
  return (
    <main className="min-h-screen flex flex-col items-center justify-center p-8">
      <div className="max-w-4xl w-full space-y-8">
        <div className="text-center space-y-4">
          <h1 className="text-4xl font-bold tracking-tight">
            むすびえ物資支援選定ツール
          </h1>
          <p className="text-xl text-muted-foreground">
            物資支援の応募管理・抽選システム
          </p>
        </div>

        <div className="grid md:grid-cols-2 gap-6 mt-12">
          <Link
            href="/dashboard"
            className="group block p-6 bg-white border rounded-lg hover:shadow-lg transition-shadow"
          >
            <h2 className="text-2xl font-semibold mb-2 group-hover:text-primary">
              ダッシュボード
            </h2>
            <p className="text-muted-foreground">
              案件の概要と進捗状況を確認
            </p>
          </Link>

          <Link
            href="/campaigns"
            className="group block p-6 bg-white border rounded-lg hover:shadow-lg transition-shadow"
          >
            <h2 className="text-2xl font-semibold mb-2 group-hover:text-primary">
              案件管理
            </h2>
            <p className="text-muted-foreground">
              物資支援案件の作成・管理
            </p>
          </Link>

          <Link
            href="/blacklist"
            className="group block p-6 bg-white border rounded-lg hover:shadow-lg transition-shadow"
          >
            <h2 className="text-2xl font-semibold mb-2 group-hover:text-primary">
              ブラックリスト
            </h2>
            <p className="text-muted-foreground">
              活動不明団体の管理
            </p>
          </Link>

          <Link
            href="/docs"
            className="group block p-6 bg-white border rounded-lg hover:shadow-lg transition-shadow"
          >
            <h2 className="text-2xl font-semibold mb-2 group-hover:text-primary">
              ドキュメント
            </h2>
            <p className="text-muted-foreground">
              システムの使い方と仕様書
            </p>
          </Link>
        </div>

        <div className="mt-12 p-6 bg-blue-50 border border-blue-200 rounded-lg">
          <h3 className="text-lg font-semibold mb-2">主な機能</h3>
          <ul className="space-y-2 text-sm">
            <li>✓ CSVインポート・エクスポート（Grantwill互換）</li>
            <li>✓ 重複判定（代表者名・メールアドレス・団体名）</li>
            <li>✓ 過去当選者の自動除外（1年間）</li>
            <li>✓ ブラックリスト照合</li>
            <li>✓ Fisher-Yatesアルゴリズムによる公平な抽選</li>
            <li>✓ 都道府県別統計レポート</li>
            <li>✓ 当選・落選の自動通知</li>
          </ul>
        </div>

        <div className="text-center text-sm text-muted-foreground mt-8">
          <p>稼働目標: 2026年4月</p>
          <p className="mt-2">
            開発: NakajiZaiLFC | 技術スタック: Next.js 14 + Go + PostgreSQL
          </p>
        </div>
      </div>
    </main>
  );
}
