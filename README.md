# Musubie-net

Musubie-netのプロトタイプ版です。仮のデータベース（localStorage）を使用して、すぐに動作するフロントエンドアプリケーションです。

## 特徴

- ✅ **すぐに動く**: 複雑な設定不要で、すぐにビルド・実行可能
- ✅ **仮データベース**: リダイレクト時にlocalStorageで自動初期化される仮DB
- ✅ **Next.js 14**: 最新のApp Routerを使用
- ✅ **TypeScript**: 型安全な開発環境

## セットアップ

### 1. 依存関係のインストール

```bash
npm install
```

### 2. 開発サーバーの起動

```bash
npm run dev
```

ブラウザで [http://localhost:3000](http://localhost:3000) を開きます。

初回アクセス時、自動的に `/initialize` にリダイレクトされ、仮データベースが初期化されます。

### 3. ビルド

```bash
npm run build
```

### 4. 本番環境での実行

```bash
npm run start
```

## 仮データベースについて

このプロトタイプでは、ブラウザの **localStorage** を仮のデータベースとして使用しています。

### 初期化の仕組み

1. トップページ（`/`）にアクセス
2. データベースが未初期化の場合、`/initialize` にリダイレクト
3. リダイレクト先で自動的にlocalStorageにサンプルデータを書き込み
4. 初期化完了後、トップページに戻る

### データのリセット

「データベースをリセット」ボタンをクリックすると、再度 `/initialize?reset=true` にリダイレクトされ、データが初期化されます。

## プロジェクト構成

```
Musubie-net/
├── app/
│   ├── layout.tsx          # ルートレイアウト
│   ├── page.tsx            # トップページ（ユーザー・投稿一覧）
│   ├── globals.css         # グローバルスタイル
│   └── initialize/
│       └── page.tsx        # DB初期化ページ
├── lib/
│   └── tempDb.ts           # 仮データベースのロジック
├── package.json
├── tsconfig.json
├── next.config.js
└── README.md
```

## API（仮データベース）

`lib/tempDb.ts` で提供されている主な関数:

- `initializeDb()`: データベースの初期化
- `resetDb()`: データベースのリセット
- `getUsers()`: ユーザー一覧の取得
- `getPosts()`: 投稿一覧の取得
- `addPost()`: 新規投稿の追加

## 注意事項

⚠️ **これはプロトタイプ版です**

- 本番環境での使用は想定していません
- localStorageはブラウザごとに独立しています
- データは永続化されますが、ブラウザのキャッシュクリアで消えます
- 内部ロジックの正確性よりも「動作すること」を優先しています

## 今後の改善予定

- 実際のデータベース（PostgreSQL、MySQLなど）への移行
- バックエンドAPI（Next.js API Routes または別サーバー）の実装
- 認証機能の追加
- より詳細な機能実装