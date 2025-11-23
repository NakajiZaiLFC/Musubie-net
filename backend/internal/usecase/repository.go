package usecase

import (
	"context"
	"time"

	"github.com/NakajiZaiLFC/musubie-net/internal/domain"
)

// CampaignRepository は案件のリポジトリインターフェース
type CampaignRepository interface {
	Create(ctx context.Context, campaign *domain.Campaign) error
	FindByID(ctx context.Context, id string) (*domain.Campaign, error)
	FindAll(ctx context.Context) ([]domain.Campaign, error)
	Update(ctx context.Context, campaign *domain.Campaign) error
	Delete(ctx context.Context, id string) error
}

// OrganizationRepository は団体のリポジトリインターフェース
type OrganizationRepository interface {
	Create(ctx context.Context, org *domain.Organization) error
	FindByID(ctx context.Context, id string) (*domain.Organization, error)
	FindByEmail(ctx context.Context, email string) (*domain.Organization, error)
	FindAll(ctx context.Context) ([]domain.Organization, error)
	Update(ctx context.Context, org *domain.Organization) error
	Delete(ctx context.Context, id string) error
}

// ApplicationRepository は応募のリポジトリインターフェース
type ApplicationRepository interface {
	Create(ctx context.Context, app *domain.Application) error
	FindByID(ctx context.Context, id string) (*domain.Application, error)
	FindByCampaignID(ctx context.Context, campaignID string) ([]domain.Application, error)
	FindLotteryCandidates(ctx context.Context, campaignID string) ([]domain.Application, error)
	Update(ctx context.Context, app *domain.Application) error
	Delete(ctx context.Context, id string) error
}

// WinningHistoryRepository は当選履歴のリポジトリインターフェース
type WinningHistoryRepository interface {
	Create(ctx context.Context, history *domain.WinningHistory) error
	FindByOrganizationID(ctx context.Context, organizationID string) ([]domain.WinningHistory, error)
	FindRecentWinners(ctx context.Context, since time.Time) ([]domain.WinningHistory, error)
}

// BlacklistRepository はブラックリストのリポジトリインターフェース
type BlacklistRepository interface {
	Create(ctx context.Context, entry *domain.BlacklistEntry) error
	FindByID(ctx context.Context, id string) (*domain.BlacklistEntry, error)
	FindAll(ctx context.Context) ([]domain.BlacklistEntry, error)
	FindByOrganizationID(ctx context.Context, organizationID string) (*domain.BlacklistEntry, error)
	Search(ctx context.Context, query string) ([]domain.BlacklistEntry, error)
	Update(ctx context.Context, entry *domain.BlacklistEntry) error
	Delete(ctx context.Context, id string) error
}
