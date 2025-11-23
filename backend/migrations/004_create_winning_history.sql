-- 当選履歴テーブルの作成
CREATE TABLE IF NOT EXISTS winning_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id UUID NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    won_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(campaign_id, organization_id)
);

-- インデックスの作成
CREATE INDEX idx_winning_history_organization ON winning_history(organization_id);
CREATE INDEX idx_winning_history_won_at ON winning_history(won_at);

-- コメント
COMMENT ON TABLE winning_history IS '当選履歴';
COMMENT ON COLUMN winning_history.id IS '履歴ID';
COMMENT ON COLUMN winning_history.campaign_id IS '案件ID';
COMMENT ON COLUMN winning_history.organization_id IS '団体ID';
COMMENT ON COLUMN winning_history.won_at IS '当選日時';
