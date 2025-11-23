package domain

import (
	"regexp"
	"time"
)

// Organization は子ども食堂団体を表す
type Organization struct {
	ID                 string    `db:"id" json:"id"`
	Name               string    `db:"name" json:"name" binding:"required"`
	RepresentativeName string    `db:"representative_name" json:"representative_name" binding:"required"`
	Email              string    `db:"email" json:"email" binding:"required,email"`
	Phone              string    `db:"phone" json:"phone"`
	Address            string    `db:"address" json:"address"`
	Prefecture         string    `db:"prefecture" json:"prefecture" binding:"required"`
	CreatedAt          time.Time `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time `db:"updated_at" json:"updated_at"`
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Validate は団体データの検証を行う
func (o *Organization) Validate() error {
	if o.Name == "" {
		return ErrInvalidOrganizationName
	}
	if o.RepresentativeName == "" {
		return ErrInvalidRepresentativeName
	}
	if !emailRegex.MatchString(o.Email) {
		return ErrInvalidEmail
	}
	if o.Prefecture == "" {
		return ErrInvalidPrefecture
	}
	return nil
}

// NormalizedName は団体名の正規化（法人形態を除去）
func (o *Organization) NormalizedName() string {
	// NPO法人、一般社団法人などのプレフィックスを除去
	re := regexp.MustCompile(`^(NPO法人|一般社団法人|公益社団法人|一般財団法人|公益財団法人|株式会社|合同会社|有限会社)\s*`)
	return re.ReplaceAllString(o.Name, "")
}
