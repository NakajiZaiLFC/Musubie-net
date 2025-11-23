package domain

import "time"

// CampaignStatus は案件のステータスを表す
type CampaignStatus string

const (
	CampaignStatusRecruiting        CampaignStatus = "recruiting"
	CampaignStatusClosed            CampaignStatus = "closed"
	CampaignStatusLotteryInProgress CampaignStatus = "lottery_in_progress"
	CampaignStatusLotteryCompleted  CampaignStatus = "lottery_completed"
	CampaignStatusNotified          CampaignStatus = "notified"
	CampaignStatusShipping          CampaignStatus = "shipping"
	CampaignStatusCompleted         CampaignStatus = "completed"
)

// Campaign は物資支援案件を表す
type Campaign struct {
	ID         string         `db:"id" json:"id"`
	Name       string         `db:"name" json:"name" binding:"required"`
	StartDate  time.Time      `db:"start_date" json:"start_date" binding:"required"`
	EndDate    time.Time      `db:"end_date" json:"end_date" binding:"required"`
	MaxWinners int            `db:"max_winners" json:"max_winners" binding:"required,gt=0"`
	Status     CampaignStatus `db:"status" json:"status"`
	CreatedAt  time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time      `db:"updated_at" json:"updated_at"`
}

// Validate は案件データの検証を行う
func (c *Campaign) Validate() error {
	if c.Name == "" {
		return ErrInvalidCampaignName
	}
	if c.MaxWinners <= 0 {
		return ErrInvalidMaxWinners
	}
	if c.EndDate.Before(c.StartDate) {
		return ErrInvalidDateRange
	}
	return nil
}

// IsActive は案件が現在募集中かどうかを判定
func (c *Campaign) IsActive() bool {
	now := time.Now()
	return c.Status == CampaignStatusRecruiting &&
		now.After(c.StartDate) &&
		now.Before(c.EndDate)
}

// CanExecuteLottery は抽選実行可能かどうかを判定
func (c *Campaign) CanExecuteLottery() bool {
	return c.Status == CampaignStatusClosed
}
