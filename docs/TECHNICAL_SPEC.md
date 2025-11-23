# むすびえ物資支援選定ツール 技術仕様書

## 1. システムアーキテクチャ

### 1.1 全体構成

```
[ユーザー (Browser)]
    ↓ HTTPS
[Vercel: Next.js 14 Frontend]
    ↓ REST API
[Cloud Run: Go 1.21+ Backend]
    ↓ PostgreSQL Protocol
[Supabase: PostgreSQL 15 + Auth + Storage]
```

### 1.2 技術スタック

| レイヤー | 技術 | バージョン | 用途 |
|---------|------|-----------|------|
| Frontend | Next.js | 14.x | SSR/SSG、React Framework |
| Frontend | TypeScript | 5.x | 型安全性 |
| Frontend | TailwindCSS | 3.x | スタイリング |
| Frontend | Tanstack Table | 8.x | テーブルUI |
| Frontend | React Hook Form | 7.x | フォーム管理 |
| Frontend | Zod | 3.x | スキーマ検証 |
| Backend | Go | 1.21+ | API Server |
| Backend | Gin | 1.9+ | HTTPルーティング |
| Backend | sqlx | 1.3+ | データベースアクセス |
| Backend | lib/pq | 1.10+ | PostgreSQLドライバ |
| Database | PostgreSQL | 15+ | RDBMS |
| Auth | Supabase Auth | - | 認証基盤 |
| Storage | Supabase Storage | - | CSV保存 |
| Deploy | Vercel | - | Frontend Hosting |
| Deploy | Cloud Run | - | Backend Hosting |

---

## 2. データベース設計

### 2.1 スキーマ定義

#### campaigns テーブル

```sql
CREATE TABLE campaigns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    max_winners INTEGER NOT NULL CHECK (max_winners > 0),
    status VARCHAR(50) NOT NULL CHECK (status IN ('recruiting', 'closed', 'lottery_in_progress', 'lottery_completed', 'notified', 'shipping', 'completed')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_campaigns_status ON campaigns(status);
CREATE INDEX idx_campaigns_dates ON campaigns(start_date, end_date);
```

#### organizations テーブル

```sql
CREATE TABLE organizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    representative_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(50),
    address TEXT,
    prefecture VARCHAR(50) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_organizations_email ON organizations(email);
CREATE INDEX idx_organizations_prefecture ON organizations(prefecture);
CREATE INDEX idx_organizations_name ON organizations(name);
CREATE INDEX idx_organizations_representative ON organizations(representative_name);
```

#### applications テーブル

```sql
CREATE TABLE applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id UUID NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    is_duplicate BOOLEAN DEFAULT false,
    is_past_winner_excluded BOOLEAN DEFAULT false,
    is_blacklisted BOOLEAN DEFAULT false,
    status VARCHAR(50) NOT NULL CHECK (status IN ('received', 'under_review', 'pending_lottery', 'won', 'lost', 'notified', 'shipped')),
    duplicate_reason TEXT,
    exclusion_reason TEXT,
    applied_at TIMESTAMP NOT NULL DEFAULT NOW(),
    reviewed_at TIMESTAMP,
    lottery_at TIMESTAMP,
    UNIQUE(campaign_id, organization_id)
);

CREATE INDEX idx_applications_campaign ON applications(campaign_id);
CREATE INDEX idx_applications_organization ON applications(organization_id);
CREATE INDEX idx_applications_status ON applications(status);
CREATE INDEX idx_applications_flags ON applications(is_duplicate, is_past_winner_excluded, is_blacklisted);
```

#### winning_history テーブル

```sql
CREATE TABLE winning_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id UUID NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    won_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(campaign_id, organization_id)
);

CREATE INDEX idx_winning_history_organization ON winning_history(organization_id);
CREATE INDEX idx_winning_history_won_at ON winning_history(won_at);
```

#### blacklist_entries テーブル

```sql
CREATE TABLE blacklist_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID UNIQUE REFERENCES organizations(id) ON DELETE CASCADE,
    organization_name VARCHAR(255),
    representative_name VARCHAR(255),
    email VARCHAR(255),
    phone VARCHAR(50),
    address TEXT,
    reason TEXT NOT NULL,
    registered_at TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP,
    flagged_by UUID,
    notes TEXT
);

CREATE INDEX idx_blacklist_organization ON blacklist_entries(organization_id);
CREATE INDEX idx_blacklist_name ON blacklist_entries(organization_name);
CREATE INDEX idx_blacklist_email ON blacklist_entries(email);
```

#### audit_logs テーブル（監査ログ）

```sql
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID,
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id UUID,
    changes JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_user ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_entity ON audit_logs(entity_type, entity_id);
CREATE INDEX idx_audit_logs_created ON audit_logs(created_at);
```

### 2.2 Row Level Security (RLS)

```sql
-- 管理者のみアクセス可能
ALTER TABLE campaigns ENABLE ROW LEVEL SECURITY;
CREATE POLICY admin_all ON campaigns FOR ALL USING (auth.jwt() ->> 'role' = 'admin');

ALTER TABLE applications ENABLE ROW LEVEL SECURITY;
CREATE POLICY admin_all ON applications FOR ALL USING (auth.jwt() ->> 'role' = 'admin');

ALTER TABLE winning_history ENABLE ROW LEVEL SECURITY;
CREATE POLICY admin_all ON winning_history FOR ALL USING (auth.jwt() ->> 'role' = 'admin');

ALTER TABLE blacklist_entries ENABLE ROW LEVEL SECURITY;
CREATE POLICY admin_all ON blacklist_entries FOR ALL USING (auth.jwt() ->> 'role' = 'admin');
```

---

## 3. バックエンドAPI仕様 (Go)

### 3.1 ディレクトリ構造

```
backend/
├── cmd/
│   └── server/
│       └── main.go                  # エントリポイント
├── internal/
│   ├── domain/                      # ドメインモデル
│   │   ├── campaign.go
│   │   ├── organization.go
│   │   ├── application.go
│   │   ├── winning_history.go
│   │   └── blacklist.go
│   ├── repository/                  # データアクセス層
│   │   ├── campaign_repository.go
│   │   ├── organization_repository.go
│   │   ├── application_repository.go
│   │   ├── winning_history_repository.go
│   │   └── blacklist_repository.go
│   ├── usecase/                     # ビジネスロジック
│   │   ├── campaign_usecase.go
│   │   ├── duplicate_detection_usecase.go
│   │   ├── winner_history_usecase.go
│   │   ├── blacklist_matching_usecase.go
│   │   ├── lottery_usecase.go
│   │   └── report_usecase.go
│   ├── handler/                     # HTTPハンドラ
│   │   ├── campaign_handler.go
│   │   ├── application_handler.go
│   │   ├── lottery_handler.go
│   │   ├── import_handler.go
│   │   └── export_handler.go
│   └── service/                     # ヘルパーサービス
│       ├── csv_service.go
│       ├── notification_service.go
│       └── similarity_service.go
├── migrations/
│   ├── 001_create_campaigns.sql
│   ├── 002_create_organizations.sql
│   ├── 003_create_applications.sql
│   ├── 004_create_winning_history.sql
│   ├── 005_create_blacklist_entries.sql
│   └── 006_create_audit_logs.sql
├── tests/
│   ├── unit/
│   ├── integration/
│   └── e2e/
├── go.mod
└── go.sum
```

### 3.2 APIエンドポイント

#### 3.2.1 Campaign管理

```
GET    /api/v1/campaigns              # 案件一覧取得
POST   /api/v1/campaigns              # 案件作成
GET    /api/v1/campaigns/:id          # 案件詳細取得
PUT    /api/v1/campaigns/:id          # 案件更新
DELETE /api/v1/campaigns/:id          # 案件削除
PATCH  /api/v1/campaigns/:id/status   # ステータス更新
```

#### 3.2.2 Application管理

```
GET    /api/v1/campaigns/:campaign_id/applications  # 応募一覧取得
POST   /api/v1/campaigns/:campaign_id/applications  # 応募作成
GET    /api/v1/applications/:id                     # 応募詳細取得
PATCH  /api/v1/applications/:id/review              # レビュー結果更新
```

#### 3.2.3 判定処理

```
POST   /api/v1/campaigns/:campaign_id/detect-duplicates    # 重複判定実行
POST   /api/v1/campaigns/:campaign_id/check-past-winners   # 過去当選者チェック
POST   /api/v1/campaigns/:campaign_id/match-blacklist     # ブラックリスト照合
```

#### 3.2.4 抽選処理

```
POST   /api/v1/campaigns/:campaign_id/lottery       # 抽選実行
GET    /api/v1/campaigns/:campaign_id/lottery-result # 抽選結果取得
```

#### 3.2.5 CSV I/O

```
POST   /api/v1/campaigns/:campaign_id/import        # CSVインポート
GET    /api/v1/campaigns/:campaign_id/export        # CSVエクスポート
```

#### 3.2.6 レポート

```
GET    /api/v1/campaigns/:campaign_id/statistics    # 統計情報取得
GET    /api/v1/campaigns/:campaign_id/report        # レポート生成
```

#### 3.2.7 Blacklist管理

```
GET    /api/v1/blacklist                           # ブラックリスト一覧
POST   /api/v1/blacklist                           # ブラックリスト登録
DELETE /api/v1/blacklist/:id                       # ブラックリスト削除
GET    /api/v1/blacklist/search?q=keyword          # ブラックリスト検索
```

### 3.3 主要な型定義（Go）

#### domain/campaign.go

```go
package domain

import "time"

type CampaignStatus string

const (
    CampaignStatusRecruiting         CampaignStatus = "recruiting"
    CampaignStatusClosed             CampaignStatus = "closed"
    CampaignStatusLotteryInProgress  CampaignStatus = "lottery_in_progress"
    CampaignStatusLotteryCompleted   CampaignStatus = "lottery_completed"
    CampaignStatusNotified           CampaignStatus = "notified"
    CampaignStatusShipping           CampaignStatus = "shipping"
    CampaignStatusCompleted          CampaignStatus = "completed"
)

type Campaign struct {
    ID         string         `db:"id" json:"id"`
    Name       string         `db:"name" json:"name"`
    StartDate  time.Time      `db:"start_date" json:"start_date"`
    EndDate    time.Time      `db:"end_date" json:"end_date"`
    MaxWinners int            `db:"max_winners" json:"max_winners"`
    Status     CampaignStatus `db:"status" json:"status"`
    CreatedAt  time.Time      `db:"created_at" json:"created_at"`
    UpdatedAt  time.Time      `db:"updated_at" json:"updated_at"`
}
```

#### domain/application.go

```go
package domain

import "time"

type ApplicationStatus string

const (
    ApplicationStatusReceived       ApplicationStatus = "received"
    ApplicationStatusUnderReview    ApplicationStatus = "under_review"
    ApplicationStatusPendingLottery ApplicationStatus = "pending_lottery"
    ApplicationStatusWon            ApplicationStatus = "won"
    ApplicationStatusLost           ApplicationStatus = "lost"
    ApplicationStatusNotified       ApplicationStatus = "notified"
    ApplicationStatusShipped        ApplicationStatus = "shipped"
)

type Application struct {
    ID                    string            `db:"id" json:"id"`
    CampaignID            string            `db:"campaign_id" json:"campaign_id"`
    OrganizationID        string            `db:"organization_id" json:"organization_id"`
    IsDuplicate           bool              `db:"is_duplicate" json:"is_duplicate"`
    IsPastWinnerExcluded  bool              `db:"is_past_winner_excluded" json:"is_past_winner_excluded"`
    IsBlacklisted         bool              `db:"is_blacklisted" json:"is_blacklisted"`
    Status                ApplicationStatus `db:"status" json:"status"`
    DuplicateReason       *string           `db:"duplicate_reason" json:"duplicate_reason,omitempty"`
    ExclusionReason       *string           `db:"exclusion_reason" json:"exclusion_reason,omitempty"`
    AppliedAt             time.Time         `db:"applied_at" json:"applied_at"`
    ReviewedAt            *time.Time        `db:"reviewed_at" json:"reviewed_at,omitempty"`
    LotteryAt             *time.Time        `db:"lottery_at" json:"lottery_at,omitempty"`
}
```

### 3.4 重複判定ロジック (usecase/duplicate_detection_usecase.go)

```go
package usecase

import (
    "context"
    "fmt"
    "strings"
    "github.com/texttheater/golang-levenshtein/levenshtein"
)

type DuplicateDetectionUseCase struct {
    applicationRepo repository.ApplicationRepository
    organizationRepo repository.OrganizationRepository
}

// 重複判定実行
func (uc *DuplicateDetectionUseCase) DetectDuplicates(ctx context.Context, campaignID string) error {
    // 1. 対象案件の全応募取得
    applications, err := uc.applicationRepo.FindByCampaignID(ctx, campaignID)
    if err != nil {
        return err
    }

    // 2. 各応募について重複チェック
    for i := 0; i < len(applications); i++ {
        for j := i + 1; j < len(applications); j++ {
            app1 := applications[i]
            app2 := applications[j]

            // 組織情報取得
            org1, _ := uc.organizationRepo.FindByID(ctx, app1.OrganizationID)
            org2, _ := uc.organizationRepo.FindByID(ctx, app2.OrganizationID)

            // 重複判定
            if uc.isDuplicate(org1, org2) {
                reason := fmt.Sprintf("重複疑い: %s との一致", org2.Name)
                app1.IsDuplicate = true
                app1.DuplicateReason = &reason
                uc.applicationRepo.Update(ctx, app1)
            }
        }
    }

    return nil
}

// 重複判定ロジック
func (uc *DuplicateDetectionUseCase) isDuplicate(org1, org2 *domain.Organization) bool {
    // 条件1: 代表者名 AND メールアドレス
    if org1.RepresentativeName == org2.RepresentativeName && org1.Email == org2.Email {
        return true
    }

    // 条件2: 代表者名 AND 団体名
    if org1.RepresentativeName == org2.RepresentativeName &&
       uc.similarityScore(org1.Name, org2.Name) > 0.85 {
        return true
    }

    // 条件3: メールアドレス AND 団体名
    if org1.Email == org2.Email &&
       uc.similarityScore(org1.Name, org2.Name) > 0.85 {
        return true
    }

    return false
}

// Levenshtein距離による類似度計算
func (uc *DuplicateDetectionUseCase) similarityScore(str1, str2 string) float64 {
    str1 = strings.ToLower(str1)
    str2 = strings.ToLower(str2)

    distance := levenshtein.DistanceForStrings([]rune(str1), []rune(str2), levenshtein.DefaultOptions)
    maxLen := float64(max(len(str1), len(str2)))

    if maxLen == 0 {
        return 1.0
    }

    return 1.0 - float64(distance)/maxLen
}

func max(a, b int) int {
    if a > b {
        return a
    }
    return b
}
```

### 3.5 抽選ロジック (usecase/lottery_usecase.go)

```go
package usecase

import (
    "context"
    "math/rand"
    "time"
)

type LotteryUseCase struct {
    applicationRepo repository.ApplicationRepository
    winningHistoryRepo repository.WinningHistoryRepository
}

type LotteryRequest struct {
    CampaignID  string
    MaxWinners  int
    EnableRegionalBalance bool
}

type LotteryResult struct {
    Winners []domain.Application
    Losers  []domain.Application
    Statistics map[string]int // prefecture -> count
}

// Fisher-Yates Shuffleによる抽選
func (uc *LotteryUseCase) ExecuteLottery(ctx context.Context, req LotteryRequest) (*LotteryResult, error) {
    // 1. 抽選対象者取得（除外判定パス済み）
    candidates, err := uc.applicationRepo.FindLotteryCandidates(ctx, req.CampaignID)
    if err != nil {
        return nil, err
    }

    // 2. Fisher-Yates Shuffle
    rand.Seed(time.Now().UnixNano())
    for i := len(candidates) - 1; i > 0; i-- {
        j := rand.Intn(i + 1)
        candidates[i], candidates[j] = candidates[j], candidates[i]
    }

    // 3. 当選者決定
    winnerCount := min(req.MaxWinners, len(candidates))
    winners := candidates[:winnerCount]
    losers := candidates[winnerCount:]

    // 4. ステータス更新
    now := time.Now()
    for _, winner := range winners {
        winner.Status = domain.ApplicationStatusWon
        winner.LotteryAt = &now
        uc.applicationRepo.Update(ctx, &winner)

        // 当選履歴に記録
        uc.winningHistoryRepo.Create(ctx, &domain.WinningHistory{
            CampaignID:     req.CampaignID,
            OrganizationID: winner.OrganizationID,
            WonAt:          now,
        })
    }

    for _, loser := range losers {
        loser.Status = domain.ApplicationStatusLost
        loser.LotteryAt = &now
        uc.applicationRepo.Update(ctx, &loser)
    }

    // 5. 統計情報生成
    statistics := uc.generateStatistics(winners)

    return &LotteryResult{
        Winners:    winners,
        Losers:     losers,
        Statistics: statistics,
    }, nil
}

func (uc *LotteryUseCase) generateStatistics(winners []domain.Application) map[string]int {
    stats := make(map[string]int)
    // 都道府県別集計ロジック
    return stats
}

func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}
```

---

## 4. フロントエンド仕様 (TypeScript/Next.js)

### 4.1 ディレクトリ構造

```
frontend/
├── app/
│   ├── layout.tsx                   # ルートレイアウト
│   ├── page.tsx                     # トップページ
│   ├── login/
│   │   └── page.tsx                 # ログイン画面
│   ├── dashboard/
│   │   └── page.tsx                 # ダッシュボード
│   ├── campaigns/
│   │   ├── page.tsx                 # 案件一覧
│   │   ├── [id]/
│   │   │   ├── page.tsx             # 案件詳細
│   │   │   ├── applications/page.tsx # 応募一覧
│   │   │   ├── review/page.tsx      # 重複・除外確認
│   │   │   └── lottery/page.tsx     # 抽選実行
│   └── blacklist/
│       └── page.tsx                 # ブラックリスト管理
├── components/
│   ├── ui/                          # 共通UIコンポーネント
│   │   ├── button.tsx
│   │   ├── table.tsx
│   │   ├── dialog.tsx
│   │   └── form.tsx
│   ├── campaigns/
│   │   ├── CampaignList.tsx
│   │   ├── CampaignForm.tsx
│   │   └── CampaignCard.tsx
│   ├── applications/
│   │   ├── ApplicationTable.tsx
│   │   ├── ApplicationFilter.tsx
│   │   └── ApplicationReview.tsx
│   └── lottery/
│       ├── LotteryConfig.tsx
│       ├── LotteryResult.tsx
│       └── StatisticsChart.tsx
├── lib/
│   ├── supabase.ts                  # Supabaseクライアント
│   ├── api.ts                       # APIクライアント
│   ├── schemas.ts                   # Zodスキーマ
│   └── utils.ts                     # ユーティリティ
├── types/
│   ├── campaign.ts
│   ├── application.ts
│   └── api.ts
├── next.config.js
├── tailwind.config.js
├── tsconfig.json
└── package.json
```

### 4.2 型定義 (types/campaign.ts)

```typescript
export type CampaignStatus =
  | 'recruiting'
  | 'closed'
  | 'lottery_in_progress'
  | 'lottery_completed'
  | 'notified'
  | 'shipping'
  | 'completed';

export interface Campaign {
  id: string;
  name: string;
  start_date: string;
  end_date: string;
  max_winners: number;
  status: CampaignStatus;
  created_at: string;
  updated_at: string;
}

export interface CampaignStatistics {
  total_applications: number;
  by_prefecture: Record<string, number>;
  duplicate_count: number;
  excluded_count: number;
  blacklisted_count: number;
  lottery_candidates: number;
}
```

### 4.3 APIクライアント (lib/api.ts)

```typescript
import { Campaign, Application, LotteryResult } from '@/types';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1';

export class ApiClient {
  private baseURL: string;
  private token: string | null = null;

  constructor(baseURL: string = API_BASE_URL) {
    this.baseURL = baseURL;
  }

  setToken(token: string) {
    this.token = token;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const headers: HeadersInit = {
      'Content-Type': 'application/json',
      ...(this.token && { Authorization: `Bearer ${this.token}` }),
      ...options.headers,
    };

    const response = await fetch(`${this.baseURL}${endpoint}`, {
      ...options,
      headers,
    });

    if (!response.ok) {
      throw new Error(`API Error: ${response.statusText}`);
    }

    return response.json();
  }

  // Campaign APIs
  async getCampaigns(): Promise<Campaign[]> {
    return this.request<Campaign[]>('/campaigns');
  }

  async getCampaign(id: string): Promise<Campaign> {
    return this.request<Campaign>(`/campaigns/${id}`);
  }

  async createCampaign(data: Partial<Campaign>): Promise<Campaign> {
    return this.request<Campaign>('/campaigns', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  // Application APIs
  async getApplications(campaignId: string): Promise<Application[]> {
    return this.request<Application[]>(`/campaigns/${campaignId}/applications`);
  }

  // 判定処理
  async detectDuplicates(campaignId: string): Promise<void> {
    return this.request<void>(`/campaigns/${campaignId}/detect-duplicates`, {
      method: 'POST',
    });
  }

  async checkPastWinners(campaignId: string): Promise<void> {
    return this.request<void>(`/campaigns/${campaignId}/check-past-winners`, {
      method: 'POST',
    });
  }

  async matchBlacklist(campaignId: string): Promise<void> {
    return this.request<void>(`/campaigns/${campaignId}/match-blacklist`, {
      method: 'POST',
    });
  }

  // 抽選処理
  async executeLottery(campaignId: string, maxWinners: number): Promise<LotteryResult> {
    return this.request<LotteryResult>(`/campaigns/${campaignId}/lottery`, {
      method: 'POST',
      body: JSON.stringify({ max_winners: maxWinners }),
    });
  }

  // CSV I/O
  async importCSV(campaignId: string, file: File): Promise<void> {
    const formData = new FormData();
    formData.append('file', file);

    return fetch(`${this.baseURL}/campaigns/${campaignId}/import`, {
      method: 'POST',
      headers: {
        ...(this.token && { Authorization: `Bearer ${this.token}` }),
      },
      body: formData,
    }).then(res => res.json());
  }

  async exportCSV(campaignId: string): Promise<Blob> {
    const response = await fetch(`${this.baseURL}/campaigns/${campaignId}/export`, {
      headers: {
        ...(this.token && { Authorization: `Bearer ${this.token}` }),
      },
    });
    return response.blob();
  }
}

export const apiClient = new ApiClient();
```

### 4.4 応募一覧テーブル (components/applications/ApplicationTable.tsx)

```typescript
'use client';

import { useMemo } from 'react';
import { useTable, useSortBy, useFilters, Column } from '@tanstack/react-table';
import { Application } from '@/types';

interface Props {
  applications: Application[];
  onReview: (application: Application) => void;
}

export function ApplicationTable({ applications, onReview }: Props) {
  const columns = useMemo<Column<Application>[]>(
    () => [
      {
        header: 'ID',
        accessorKey: 'id',
      },
      {
        header: '団体名',
        accessorKey: 'organization.name',
      },
      {
        header: '代表者名',
        accessorKey: 'organization.representative_name',
      },
      {
        header: '都道府県',
        accessorKey: 'organization.prefecture',
      },
      {
        header: 'ステータス',
        accessorKey: 'status',
        cell: ({ row }) => (
          <StatusBadge status={row.original.status} />
        ),
      },
      {
        header: '判定',
        cell: ({ row }) => (
          <FlagBadges application={row.original} />
        ),
      },
      {
        header: 'アクション',
        cell: ({ row }) => (
          <button onClick={() => onReview(row.original)}>
            レビュー
          </button>
        ),
      },
    ],
    [onReview]
  );

  // Tanstack Tableの設定は省略

  return (
    <div className="overflow-x-auto">
      <table className="min-w-full divide-y divide-gray-200">
        {/* テーブルのレンダリング */}
      </table>
    </div>
  );
}

function StatusBadge({ status }: { status: string }) {
  const colors = {
    received: 'bg-blue-100 text-blue-800',
    under_review: 'bg-yellow-100 text-yellow-800',
    won: 'bg-green-100 text-green-800',
    lost: 'bg-red-100 text-red-800',
  };

  return (
    <span className={`px-2 py-1 rounded-full text-xs font-semibold ${colors[status] || ''}`}>
      {status}
    </span>
  );
}

function FlagBadges({ application }: { application: Application }) {
  return (
    <div className="flex gap-1">
      {application.is_duplicate && (
        <span className="px-2 py-1 bg-red-100 text-red-800 rounded text-xs">重複疑い</span>
      )}
      {application.is_past_winner_excluded && (
        <span className="px-2 py-1 bg-yellow-100 text-yellow-800 rounded text-xs">過去当選</span>
      )}
      {application.is_blacklisted && (
        <span className="px-2 py-1 bg-gray-100 text-gray-800 rounded text-xs">ブラックリスト</span>
      )}
    </div>
  );
}
```

---

## 5. CSV入出力仕様

### 5.1 入力CSVフォーマット（Grantwill形式）

```csv
団体名,代表者名,メールアドレス,電話番号,住所,都道府県
NPO法人○○,山田太郎,example@example.com,03-1234-5678,東京都渋谷区...,東京都
```

### 5.2 出力CSVフォーマット（当選結果）

```csv
案件ID,団体ID,団体名,代表者名,メールアドレス,都道府県,結果,抽選日時
uuid-1,uuid-2,NPO法人○○,山田太郎,example@example.com,東京都,当選,2026-03-01 10:00:00
```

### 5.3 CSV処理ロジック (service/csv_service.go)

```go
package service

import (
    "encoding/csv"
    "io"
    "strings"
)

type CSVService struct{}

func (s *CSVService) ParseCSV(reader io.Reader) ([]map[string]string, error) {
    csvReader := csv.NewReader(reader)

    // ヘッダー読み取り
    headers, err := csvReader.Read()
    if err != nil {
        return nil, err
    }

    var records []map[string]string
    for {
        row, err := csvReader.Read()
        if err == io.EOF {
            break
        }
        if err != nil {
            return nil, err
        }

        record := make(map[string]string)
        for i, value := range row {
            if i < len(headers) {
                record[headers[i]] = strings.TrimSpace(value)
            }
        }
        records = append(records, record)
    }

    return records, nil
}

func (s *CSVService) GenerateCSV(applications []domain.Application) (string, error) {
    // CSV生成ロジック
    // ...
    return "", nil
}
```

---

## 6. 環境変数設定

### 6.1 バックエンド (.env)

```bash
# Database
DATABASE_URL=postgresql://user:password@host:5432/musubie_db
SUPABASE_URL=https://xxx.supabase.co
SUPABASE_ANON_KEY=xxx

# Server
PORT=8080
ENV=development

# CORS
ALLOWED_ORIGINS=http://localhost:3000,https://yourdomain.com

# Notification
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USER=noreply@example.com
SMTP_PASSWORD=xxx
```

### 6.2 フロントエンド (.env.local)

```bash
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_SUPABASE_URL=https://xxx.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=xxx
```

---

## 7. 開発・テスト・デプロイ

### 7.1 ローカル開発

```bash
# バックエンド
cd backend
go mod download
go run cmd/server/main.go

# フロントエンド
cd frontend
npm install
npm run dev
```

### 7.2 テスト実行

```bash
# バックエンド
cd backend
go test ./... -v -cover

# フロントエンド
cd frontend
npm test
```

### 7.3 デプロイ

```bash
# フロントエンド (Vercel)
vercel deploy --prod

# バックエンド (Cloud Run)
gcloud run deploy musubie-backend \
  --source . \
  --region asia-northeast1 \
  --allow-unauthenticated
```

---

## 8. セキュリティチェックリスト

- [ ] HTTPS強制
- [ ] CORS設定
- [ ] CSP (Content Security Policy) 設定
- [ ] SQLインジェクション対策（Prepared Statement）
- [ ] XSS対策（入力サニタイゼーション）
- [ ] CSVインジェクション対策
- [ ] 認証トークンの安全な保管
- [ ] パスワードハッシュ化（bcrypt）
- [ ] Rate Limiting
- [ ] 監査ログ記録

---

## 9. パフォーマンス最適化

### 9.1 データベース

- インデックス設定
- N+1クエリの排除
- コネクションプーリング

### 9.2 API

- ページネーション実装
- レスポンスキャッシュ
- gzip圧縮

### 9.3 フロントエンド

- コード分割（dynamic import）
- 画像最適化
- CDN活用

---

## 10. 今後の改善点

1. WebSocket導入（リアルタイム進捗更新）
2. バックグラウンドジョブキュー（重い処理の非同期化）
3. メトリクス収集（Prometheus + Grafana）
4. エラートラッキング（Sentry）
5. E2Eテストの自動化（Playwright）
