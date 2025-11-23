-- 団体テーブルの作成
CREATE TABLE IF NOT EXISTS organizations (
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

-- インデックスの作成
CREATE INDEX idx_organizations_email ON organizations(email);
CREATE INDEX idx_organizations_prefecture ON organizations(prefecture);
CREATE INDEX idx_organizations_name ON organizations(name);
CREATE INDEX idx_organizations_representative ON organizations(representative_name);

-- コメント
COMMENT ON TABLE organizations IS '子ども食堂団体マスタ';
COMMENT ON COLUMN organizations.id IS '団体ID';
COMMENT ON COLUMN organizations.name IS '団体名';
COMMENT ON COLUMN organizations.representative_name IS '代表者名';
COMMENT ON COLUMN organizations.email IS 'メールアドレス';
COMMENT ON COLUMN organizations.phone IS '電話番号';
COMMENT ON COLUMN organizations.address IS '住所';
COMMENT ON COLUMN organizations.prefecture IS '都道府県';
