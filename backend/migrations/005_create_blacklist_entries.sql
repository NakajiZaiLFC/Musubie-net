-- ブラックリストテーブルの作成
CREATE TABLE IF NOT EXISTS blacklist_entries (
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

-- インデックスの作成
CREATE INDEX idx_blacklist_organization ON blacklist_entries(organization_id);
CREATE INDEX idx_blacklist_name ON blacklist_entries(organization_name);
CREATE INDEX idx_blacklist_email ON blacklist_entries(email);

-- コメント
COMMENT ON TABLE blacklist_entries IS '活動不明団体ブラックリスト';
COMMENT ON COLUMN blacklist_entries.id IS 'エントリID';
COMMENT ON COLUMN blacklist_entries.organization_id IS '団体ID';
COMMENT ON COLUMN blacklist_entries.organization_name IS '団体名';
COMMENT ON COLUMN blacklist_entries.representative_name IS '代表者名';
COMMENT ON COLUMN blacklist_entries.email IS 'メールアドレス';
COMMENT ON COLUMN blacklist_entries.phone IS '電話番号';
COMMENT ON COLUMN blacklist_entries.address IS '住所';
COMMENT ON COLUMN blacklist_entries.reason IS '除外理由';
COMMENT ON COLUMN blacklist_entries.registered_at IS '登録日時';
COMMENT ON COLUMN blacklist_entries.expires_at IS '除外期限';
COMMENT ON COLUMN blacklist_entries.flagged_by IS '登録者ID';
COMMENT ON COLUMN blacklist_entries.notes IS '備考';
