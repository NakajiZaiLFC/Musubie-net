-- 案件テーブルの作成
CREATE TABLE IF NOT EXISTS campaigns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    max_winners INTEGER NOT NULL CHECK (max_winners > 0),
    status VARCHAR(50) NOT NULL CHECK (status IN (
        'recruiting',
        'closed',
        'lottery_in_progress',
        'lottery_completed',
        'notified',
        'shipping',
        'completed'
    )),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- インデックスの作成
CREATE INDEX idx_campaigns_status ON campaigns(status);
CREATE INDEX idx_campaigns_dates ON campaigns(start_date, end_date);

-- コメント
COMMENT ON TABLE campaigns IS '物資支援案件';
COMMENT ON COLUMN campaigns.id IS '案件ID';
COMMENT ON COLUMN campaigns.name IS '案件名';
COMMENT ON COLUMN campaigns.start_date IS '募集開始日';
COMMENT ON COLUMN campaigns.end_date IS '募集終了日';
COMMENT ON COLUMN campaigns.max_winners IS '当選上限数';
COMMENT ON COLUMN campaigns.status IS 'ステータス';
