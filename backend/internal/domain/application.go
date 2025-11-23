package domain

import "time"

// ApplicationStatus は応募のステータスを表す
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

// Application は物資支援への応募を表す
type Application struct {
	ID                   string            `db:"id" json:"id"`
	CampaignID           string            `db:"campaign_id" json:"campaign_id" binding:"required"`
	OrganizationID       string            `db:"organization_id" json:"organization_id" binding:"required"`
	IsDuplicate          bool              `db:"is_duplicate" json:"is_duplicate"`
	IsPastWinnerExcluded bool              `db:"is_past_winner_excluded" json:"is_past_winner_excluded"`
	IsBlacklisted        bool              `db:"is_blacklisted" json:"is_blacklisted"`
	Status               ApplicationStatus `db:"status" json:"status"`
	DuplicateReason      *string           `db:"duplicate_reason" json:"duplicate_reason,omitempty"`
	ExclusionReason      *string           `db:"exclusion_reason" json:"exclusion_reason,omitempty"`
	AppliedAt            time.Time         `db:"applied_at" json:"applied_at"`
	ReviewedAt           *time.Time        `db:"reviewed_at" json:"reviewed_at,omitempty"`
	LotteryAt            *time.Time        `db:"lottery_at" json:"lottery_at,omitempty"`
}

// Validate は応募データの検証を行う
func (a *Application) Validate() error {
	if a.CampaignID == "" {
		return ErrInvalidCampaignID
	}
	if a.OrganizationID == "" {
		return ErrInvalidOrganizationID
	}
	return nil
}

// IsExcluded は除外対象かどうかを判定
func (a *Application) IsExcluded() bool {
	return a.IsDuplicate || a.IsPastWinnerExcluded || a.IsBlacklisted
}

// CanParticipateInLottery は抽選対象かどうかを判定
func (a *Application) CanParticipateInLottery() bool {
	return !a.IsExcluded() && a.Status == ApplicationStatusPendingLottery
}

// MarkAsDuplicate は重複フラグを設定
func (a *Application) MarkAsDuplicate(reason string) {
	a.IsDuplicate = true
	a.DuplicateReason = &reason
	a.Status = ApplicationStatusUnderReview
}

// MarkAsPastWinnerExcluded は過去当選者除外フラグを設定
func (a *Application) MarkAsPastWinnerExcluded(reason string) {
	a.IsPastWinnerExcluded = true
	a.ExclusionReason = &reason
	a.Status = ApplicationStatusUnderReview
}

// MarkAsBlacklisted はブラックリストフラグを設定
func (a *Application) MarkAsBlacklisted(reason string) {
	a.IsBlacklisted = true
	a.ExclusionReason = &reason
	a.Status = ApplicationStatusUnderReview
}

// Approve はレビュー承認（抽選対象にする）
func (a *Application) Approve() {
	a.IsDuplicate = false
	a.IsPastWinnerExcluded = false
	a.IsBlacklisted = false
	a.Status = ApplicationStatusPendingLottery
	now := time.Now()
	a.ReviewedAt = &now
}

// MarkAsWinner は当選処理
func (a *Application) MarkAsWinner() {
	a.Status = ApplicationStatusWon
	now := time.Now()
	a.LotteryAt = &now
}

// MarkAsLost は落選処理
func (a *Application) MarkAsLost() {
	a.Status = ApplicationStatusLost
	now := time.Now()
	a.LotteryAt = &now
}
