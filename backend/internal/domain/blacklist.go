package domain

import "time"

// BlacklistEntry はブラックリストエントリを表す
type BlacklistEntry struct {
	ID                 string     `db:"id" json:"id"`
	OrganizationID     *string    `db:"organization_id" json:"organization_id,omitempty"`
	OrganizationName   *string    `db:"organization_name" json:"organization_name,omitempty"`
	RepresentativeName *string    `db:"representative_name" json:"representative_name,omitempty"`
	Email              *string    `db:"email" json:"email,omitempty"`
	Phone              *string    `db:"phone" json:"phone,omitempty"`
	Address            *string    `db:"address" json:"address,omitempty"`
	Reason             string     `db:"reason" json:"reason" binding:"required"`
	RegisteredAt       time.Time  `db:"registered_at" json:"registered_at"`
	ExpiresAt          *time.Time `db:"expires_at" json:"expires_at,omitempty"`
	FlaggedBy          *string    `db:"flagged_by" json:"flagged_by,omitempty"`
	Notes              *string    `db:"notes" json:"notes,omitempty"`
}

// Validate はブラックリストエントリの検証を行う
func (b *BlacklistEntry) Validate() error {
	if b.Reason == "" {
		return ErrInvalidReason
	}
	// 少なくとも1つの識別情報が必要
	if b.OrganizationID == nil &&
		b.OrganizationName == nil &&
		b.RepresentativeName == nil &&
		b.Email == nil &&
		b.Phone == nil &&
		b.Address == nil {
		return ErrInsufficientBlacklistInfo
	}
	return nil
}

// IsExpired は有効期限切れかどうかを判定
func (b *BlacklistEntry) IsExpired() bool {
	if b.ExpiresAt == nil {
		return false // 有効期限なしの場合は永続的
	}
	return time.Now().After(*b.ExpiresAt)
}

// Matches は組織がブラックリストに該当するかを判定
func (b *BlacklistEntry) Matches(org *Organization) (bool, string) {
	// 組織IDによる完全一致
	if b.OrganizationID != nil && *b.OrganizationID == org.ID {
		return true, "組織ID一致"
	}

	// メールアドレスによる完全一致
	if b.Email != nil && *b.Email == org.Email {
		return true, "メールアドレス一致"
	}

	// 代表者名による完全一致
	if b.RepresentativeName != nil && *b.RepresentativeName == org.RepresentativeName {
		return true, "代表者名一致"
	}

	// 電話番号による完全一致
	if b.Phone != nil && org.Phone != "" && *b.Phone == org.Phone {
		return true, "電話番号一致"
	}

	// 団体名の部分一致（正規化後）
	if b.OrganizationName != nil {
		blacklistOrg := &Organization{Name: *b.OrganizationName}
		if blacklistOrg.NormalizedName() == org.NormalizedName() {
			return true, "団体名一致（正規化後）"
		}
	}

	return false, ""
}
