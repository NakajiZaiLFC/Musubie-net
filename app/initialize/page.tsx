'use client'

import { Suspense, useEffect } from 'react'
import { useRouter, useSearchParams } from 'next/navigation'
import { initializeDb, resetDb } from '@/lib/tempDb'

function InitializeContent() {
  const router = useRouter()
  const searchParams = useSearchParams()
  const isReset = searchParams.get('reset') === 'true'

  useEffect(() => {
    // リダイレクト時にデータベースを初期化
    if (isReset) {
      resetDb()
    } else {
      initializeDb()
    }

    // 初期化後、ホームページにリダイレクト
    setTimeout(() => {
      router.push('/')
    }, 1000)
  }, [router, isReset])

  return (
    <div className="container">
      <div className="card">
        <h1 style={{ marginBottom: '20px', fontSize: '32px' }}>
          {isReset ? 'データベースをリセット中...' : 'データベースを初期化中...'}
        </h1>
        <p>しばらくお待ちください...</p>
      </div>
    </div>
  )
}

export default function InitializePage() {
  return (
    <Suspense fallback={<div className="container"><div className="card"><p>読み込み中...</p></div></div>}>
      <InitializeContent />
    </Suspense>
  )
}
