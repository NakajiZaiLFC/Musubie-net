package domain

import "time"

// WinningHistory は当選履歴を表す
type WinningHistory struct {
	ID             string    `db:"id" json:"id"`
	CampaignID     string    `db:"campaign_id" json:"campaign_id" binding:"required"`
	OrganizationID string    `db:"organization_id" json:"organization_id" binding:"required"`
	WonAt          time.Time `db:"won_at" json:"won_at"`
}

// Validate は当選履歴データの検証を行う
func (w *WinningHistory) Validate() error {
	if w.CampaignID == "" {
		return ErrInvalidCampaignID
	}
	if w.OrganizationID == "" {
		return ErrInvalidOrganizationID
	}
	return nil
}

// IsWithinOneYear は1年以内の当選かどうかを判定
func (w *WinningHistory) IsWithinOneYear() bool {
	oneYearAgo := time.Now().AddDate(-1, 0, 0)
	return w.WonAt.After(oneYearAgo)
}
