# むすびえ物資支援選定ツール

物資支援の応募管理・抽選を自動化するシステムです。Grantwillとの連携により、重複判定、過去当選者除外、公平な抽選を実現します。

## プロジェクト概要

- **稼働目標**: 2026年4月
- **対象**: むすびえ物資支援事業
- **目的**: 手動作業50%削減、エラー率90%削減

## 主な機能

### コア機能
- ✅ **CSVインポート・エクスポート** (Grantwill形式互換)
- ✅ **重複判定** (代表者名・メールアドレス・団体名による自動検出)
- ✅ **過去当選者管理** (直近1年間の自動除外)
- ✅ **ブラックリスト照合** (活動不明団体の検出)
- ✅ **公平な抽選** (Fisher-Yatesアルゴリズム)
- ✅ **統計レポート** (都道府県別集計)
- ✅ **自動通知** (当選・落選のメール送信)

### 管理画面
- ダッシュボード (進捗状況表示)
- 案件管理 (作成・編集・削除)
- 応募データ一覧 (フィルタ・検索)
- 重複・除外確認 (手動レビュー)
- 抽選実行 (パラメータ設定・結果表示)
- ブラックリスト管理

## 技術スタック

| レイヤー | 技術 | バージョン |
|---------|------|-----------|
| Frontend | Next.js | 14.x |
| Frontend | TypeScript | 5.x |
| Frontend | TailwindCSS | 3.x |
| Backend | Go | 1.21+ |
| Backend | Gin | 1.9+ |
| Database | PostgreSQL | 15+ |
| Database | Supabase | - |
| Deploy | Vercel | - |
| Deploy | Cloud Run | - |

## プロジェクト構造

```
musubie-net/
├── docs/                    # ドキュメント
│   ├── AGENT_SPEC.md        # エージェント仕様書
│   ├── TECHNICAL_SPEC.md    # 技術仕様書
│   └── REQUIREMENTS.md      # 要件定義書
├── backend/                 # Go API
│   ├── cmd/
│   │   └── server/
│   │       └── main.go      # エントリポイント
│   ├── internal/
│   │   ├── domain/          # ドメインモデル
│   │   ├── repository/      # データアクセス層
│   │   ├── usecase/         # ビジネスロジック
│   │   ├── handler/         # HTTPハンドラ
│   │   └── service/         # ヘルパーサービス
│   ├── migrations/          # DBマイグレーション
│   └── tests/               # テストコード
├── frontend/                # Next.js
│   ├── app/                 # App Router
│   ├── components/          # UIコンポーネント
│   ├── lib/                 # ユーティリティ
│   └── types/               # 型定義
└── README.md                # このファイル
```

## セットアップ

### 前提条件

- Go 1.21以上
- Node.js 20以上
- PostgreSQL 15以上 (またはSupabase)
- Git

### 環境変数設定

#### バックエンド (.env)

```bash
# Database
DATABASE_URL=postgresql://user:password@host:5432/musubie_db
SUPABASE_URL=https://xxx.supabase.co
SUPABASE_ANON_KEY=your_anon_key

# Server
PORT=8080
ENV=development

# CORS
ALLOWED_ORIGINS=http://localhost:3000
```

#### フロントエンド (.env.local)

```bash
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_SUPABASE_URL=https://xxx.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=your_anon_key
```

### ローカル開発

#### 1. リポジトリのクローン

```bash
git clone https://github.com/NakajiZaiLFC/Musubie-net.git
cd Musubie-net
```

#### 2. バックエンドの起動

```bash
cd backend

# 依存関係のインストール
go mod download

# データベースマイグレーション
psql -U postgres -d musubie_db -f migrations/001_create_campaigns.sql
psql -U postgres -d musubie_db -f migrations/002_create_organizations.sql
psql -U postgres -d musubie_db -f migrations/003_create_applications.sql
psql -U postgres -d musubie_db -f migrations/004_create_winning_history.sql
psql -U postgres -d musubie_db -f migrations/005_create_blacklist_entries.sql
psql -U postgres -d musubie_db -f migrations/006_create_audit_logs.sql

# サーバー起動
go run cmd/server/main.go
```

バックエンドは `http://localhost:8080` で起動します。

#### 3. フロントエンドの起動

```bash
cd frontend

# 依存関係のインストール
npm install

# 開発サーバー起動
npm run dev
```

フロントエンドは `http://localhost:3000` で起動します。

### テスト実行

#### バックエンド

```bash
cd backend
go test ./... -v -cover
```

#### フロントエンド

```bash
cd frontend
npm test
```

## データベーススキーマ

主要なテーブル:

- **campaigns**: 物資支援案件
- **organizations**: 子ども食堂団体マスタ
- **applications**: 応募情報
- **winning_history**: 当選履歴
- **blacklist_entries**: ブラックリスト
- **audit_logs**: 監査ログ

詳細は `docs/TECHNICAL_SPEC.md` を参照してください。

## API エンドポイント

### Campaign管理

```
GET    /api/v1/campaigns              # 案件一覧取得
POST   /api/v1/campaigns              # 案件作成
GET    /api/v1/campaigns/:id          # 案件詳細取得
PUT    /api/v1/campaigns/:id          # 案件更新
DELETE /api/v1/campaigns/:id          # 案件削除
```

### 判定処理

```
POST   /api/v1/campaigns/:id/detect-duplicates    # 重複判定実行
POST   /api/v1/campaigns/:id/check-past-winners   # 過去当選者チェック
POST   /api/v1/campaigns/:id/match-blacklist      # ブラックリスト照合
```

### 抽選処理

```
POST   /api/v1/campaigns/:id/lottery       # 抽選実行
GET    /api/v1/campaigns/:id/lottery-result # 抽選結果取得
```

### CSV I/O

```
POST   /api/v1/campaigns/:id/import        # CSVインポート
GET    /api/v1/campaigns/:id/export        # CSVエクスポート
```

詳細は `docs/TECHNICAL_SPEC.md` を参照してください。

## デプロイ

### フロントエンド (Vercel)

```bash
cd frontend
vercel deploy --prod
```

### バックエンド (Cloud Run)

```bash
cd backend
gcloud run deploy musubie-backend \
  --source . \
  --region asia-northeast1 \
  --allow-unauthenticated
```

## 開発フェーズ

| フェーズ | 期間 | 主要タスク |
|---------|------|-----------|
| Phase 0 | 2週間 | 現状把握・要件精査 |
| Phase 1 | 3週間 | 基本設計 (ERD・API設計) |
| Phase 2 | 2週間 | 詳細設計 (画面仕様・抽選ロジック) |
| Phase 3 | 7週間 | 実装 (MVP完成) |
| Phase 4 | 3週間 | テスト・調整 |
| Phase 5 | 2週間 | 本番移行・定着 |

詳細は `docs/REQUIREMENTS.md` を参照してください。

## 成功基準

### 機能要件
- 重複判定精度: 誤検知率5%以下
- 抽選処理時間: 1,000件あたり5分以内
- CSV連携: Grantwill形式との100%互換性

### 非機能要件
- 可用性: 99%以上
- レスポンスタイム: 画面遷移3秒以内
- データ損失: ゼロ

### 業務効果
- 作業時間50%削減達成
- エラー率90%削減達成
- 2026年4月稼働

## ドキュメント

- [エージェント仕様書](docs/AGENT_SPEC.md) - 各エージェントの役割と機能
- [技術仕様書](docs/TECHNICAL_SPEC.md) - アーキテクチャと実装詳細
- [要件定義書](docs/REQUIREMENTS.md) - システム要件と開発計画

## ライセンス

このプロジェクトは内部利用のため、ライセンスは適用されません。

## コントリビューション

開発チーム内部のプロジェクトのため、外部からのコントリビューションは受け付けていません。

## サポート

問い合わせ先: 中島 (NakajiZaiLFC)

---

**開発開始**: 2025年11月
**稼働目標**: 2026年4月
**技術選定**: Next.js 14 + Go 1.21 + PostgreSQL 15 + Supabase
