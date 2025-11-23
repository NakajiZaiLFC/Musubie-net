-- 監査ログテーブルの作成
CREATE TABLE IF NOT EXISTS audit_logs (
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

-- インデックスの作成
CREATE INDEX idx_audit_logs_user ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_entity ON audit_logs(entity_type, entity_id);
CREATE INDEX idx_audit_logs_created ON audit_logs(created_at);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);

-- コメント
COMMENT ON TABLE audit_logs IS '監査ログ';
COMMENT ON COLUMN audit_logs.id IS 'ログID';
COMMENT ON COLUMN audit_logs.user_id IS 'ユーザーID';
COMMENT ON COLUMN audit_logs.action IS 'アクション';
COMMENT ON COLUMN audit_logs.entity_type IS 'エンティティタイプ';
COMMENT ON COLUMN audit_logs.entity_id IS 'エンティティID';
COMMENT ON COLUMN audit_logs.changes IS '変更内容（JSON）';
COMMENT ON COLUMN audit_logs.ip_address IS 'IPアドレス';
COMMENT ON COLUMN audit_logs.user_agent IS 'ユーザーエージェント';
COMMENT ON COLUMN audit_logs.created_at IS '作成日時';
