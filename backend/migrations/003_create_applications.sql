-- 応募テーブルの作成
CREATE TABLE IF NOT EXISTS applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id UUID NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    is_duplicate BOOLEAN DEFAULT false,
    is_past_winner_excluded BOOLEAN DEFAULT false,
    is_blacklisted BOOLEAN DEFAULT false,
    status VARCHAR(50) NOT NULL CHECK (status IN (
        'received',
        'under_review',
        'pending_lottery',
        'won',
        'lost',
        'notified',
        'shipped'
    )),
    duplicate_reason TEXT,
    exclusion_reason TEXT,
    applied_at TIMESTAMP NOT NULL DEFAULT NOW(),
    reviewed_at TIMESTAMP,
    lottery_at TIMESTAMP,
    UNIQUE(campaign_id, organization_id)
);

-- インデックスの作成
CREATE INDEX idx_applications_campaign ON applications(campaign_id);
CREATE INDEX idx_applications_organization ON applications(organization_id);
CREATE INDEX idx_applications_status ON applications(status);
CREATE INDEX idx_applications_flags ON applications(is_duplicate, is_past_winner_excluded, is_blacklisted);

-- コメント
COMMENT ON TABLE applications IS '応募情報';
COMMENT ON COLUMN applications.id IS '応募ID';
COMMENT ON COLUMN applications.campaign_id IS '案件ID';
COMMENT ON COLUMN applications.organization_id IS '団体ID';
COMMENT ON COLUMN applications.is_duplicate IS '重複疑いフラグ';
COMMENT ON COLUMN applications.is_past_winner_excluded IS '過去当選者除外フラグ';
COMMENT ON COLUMN applications.is_blacklisted IS 'ブラックリストフラグ';
COMMENT ON COLUMN applications.status IS '応募ステータス';
COMMENT ON COLUMN applications.duplicate_reason IS '重複理由';
COMMENT ON COLUMN applications.exclusion_reason IS '除外理由';
COMMENT ON COLUMN applications.applied_at IS '応募日時';
COMMENT ON COLUMN applications.reviewed_at IS 'レビュー日時';
COMMENT ON COLUMN applications.lottery_at IS '抽選日時';
