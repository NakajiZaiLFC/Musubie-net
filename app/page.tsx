'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import { isDbInitialized, getUsers, getPosts } from '@/lib/tempDb'
import type { User, Post } from '@/lib/tempDb'

export default function Home() {
  const router = useRouter()
  const [users, setUsers] = useState<User[]>([])
  const [posts, setPosts] = useState<Post[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    // データベースが初期化されていない場合、初期化ページにリダイレクト
    if (!isDbInitialized()) {
      router.push('/initialize')
      return
    }

    // データを読み込む
    setUsers(getUsers())
    setPosts(getPosts())
    setLoading(false)
  }, [router])

  if (loading) {
    return (
      <div className="container">
        <div className="card">
          <p>読み込み中...</p>
        </div>
      </div>
    )
  }

  return (
    <div className="container">
      <h1 style={{ marginBottom: '20px', fontSize: '32px' }}>Musubie-net</h1>

      <div className="card">
        <h2 style={{ marginBottom: '15px', fontSize: '24px' }}>ユーザー一覧</h2>
        {users.map(user => (
          <div key={user.id} style={{ marginBottom: '10px', padding: '10px', background: '#f9f9f9', borderRadius: '4px' }}>
            <strong>{user.name}</strong> ({user.email})
          </div>
        ))}
      </div>

      <div className="card">
        <h2 style={{ marginBottom: '15px', fontSize: '24px' }}>投稿一覧</h2>
        {posts.map(post => {
          const user = users.find(u => u.id === post.userId)
          return (
            <div key={post.id} style={{ marginBottom: '15px', padding: '15px', background: '#f9f9f9', borderRadius: '4px' }}>
              <h3 style={{ fontSize: '18px', marginBottom: '5px' }}>{post.title}</h3>
              <p style={{ color: '#666', marginBottom: '5px' }}>{post.content}</p>
              <small style={{ color: '#999' }}>投稿者: {user?.name || '不明'}</small>
            </div>
          )
        })}
      </div>

      <div className="card">
        <button
          className="button button-secondary"
          onClick={() => router.push('/initialize?reset=true')}
        >
          データベースをリセット
        </button>
      </div>
    </div>
  )
}
