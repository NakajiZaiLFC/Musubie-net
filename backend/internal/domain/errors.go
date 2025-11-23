package domain

import "errors"

// Campaign関連エラー
var (
	ErrInvalidCampaignName = errors.New("invalid campaign name")
	ErrInvalidMaxWinners   = errors.New("invalid max winners")
	ErrInvalidDateRange    = errors.New("invalid date range: end date must be after start date")
	ErrCampaignNotFound    = errors.New("campaign not found")
	ErrCampaignNotActive   = errors.New("campaign is not active")
)

// Organization関連エラー
var (
	ErrInvalidOrganizationName  = errors.New("invalid organization name")
	ErrInvalidRepresentativeName = errors.New("invalid representative name")
	ErrInvalidEmail             = errors.New("invalid email address")
	ErrInvalidPrefecture        = errors.New("invalid prefecture")
	ErrOrganizationNotFound     = errors.New("organization not found")
	ErrDuplicateEmail           = errors.New("email already exists")
)

// Application関連エラー
var (
	ErrInvalidCampaignID     = errors.New("invalid campaign id")
	ErrInvalidOrganizationID = errors.New("invalid organization id")
	ErrApplicationNotFound   = errors.New("application not found")
	ErrDuplicateApplication  = errors.New("duplicate application")
	ErrApplicationExcluded   = errors.New("application is excluded")
)

// Blacklist関連エラー
var (
	ErrInvalidReason             = errors.New("invalid reason")
	ErrInsufficientBlacklistInfo = errors.New("insufficient blacklist information")
	ErrBlacklistNotFound         = errors.New("blacklist entry not found")
)

// 抽選関連エラー
var (
	ErrNoLotteryCandidates = errors.New("no lottery candidates available")
	ErrLotteryAlreadyDone  = errors.New("lottery already executed for this campaign")
)

// CSV関連エラー
var (
	ErrInvalidCSVFormat   = errors.New("invalid csv format")
	ErrCSVHeaderMismatch  = errors.New("csv header mismatch")
	ErrCSVParseError      = errors.New("csv parse error")
	ErrCSVValidationError = errors.New("csv validation error")
)
