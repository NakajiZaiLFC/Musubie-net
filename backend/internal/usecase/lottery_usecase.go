package usecase

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/NakajiZaiLFC/musubie-net/internal/domain"
)

// LotteryUseCase は抽選処理のユースケース
type LotteryUseCase struct {
	applicationRepo    ApplicationRepository
	winningHistoryRepo WinningHistoryRepository
	organizationRepo   OrganizationRepository
}

// NewLotteryUseCase は新しいLotteryUseCaseを作成
func NewLotteryUseCase(
	applicationRepo ApplicationRepository,
	winningHistoryRepo WinningHistoryRepository,
	organizationRepo OrganizationRepository,
) *LotteryUseCase {
	return &LotteryUseCase{
		applicationRepo:    applicationRepo,
		winningHistoryRepo: winningHistoryRepo,
		organizationRepo:   organizationRepo,
	}
}

// LotteryRequest は抽選リクエストパラメータ
type LotteryRequest struct {
	CampaignID            string
	MaxWinners            int
	EnableRegionalBalance bool // 地域バランス調整の有効化
}

// LotteryResult は抽選結果
type LotteryResult struct {
	Winners    []domain.Application  `json:"winners"`
	Losers     []domain.Application  `json:"losers"`
	Statistics map[string]int        `json:"statistics"` // 都道府県別当選数
	TotalCount int                   `json:"total_count"`
	Timestamp  time.Time             `json:"timestamp"`
}

// ExecuteLottery は抽選を実行
func (uc *LotteryUseCase) ExecuteLottery(ctx context.Context, req LotteryRequest) (*LotteryResult, error) {
	// 1. 抽選対象者取得（除外判定パス済み）
	candidates, err := uc.applicationRepo.FindLotteryCandidates(ctx, req.CampaignID)
	if err != nil {
		return nil, fmt.Errorf("failed to get lottery candidates: %w", err)
	}

	if len(candidates) == 0 {
		return nil, domain.ErrNoLotteryCandidates
	}

	// 2. Fisher-Yates Shuffle（公平な無作為抽出）
	shuffled := uc.shuffle(candidates)

	// 3. 当選者決定
	winnerCount := min(req.MaxWinners, len(shuffled))
	winners := shuffled[:winnerCount]
	losers := shuffled[winnerCount:]

	// 4. ステータス更新と当選履歴記録
	now := time.Now()
	for i := range winners {
		winners[i].MarkAsWinner()
		if err := uc.applicationRepo.Update(ctx, &winners[i]); err != nil {
			return nil, fmt.Errorf("failed to update winner: %w", err)
		}

		// 当選履歴に記録
		history := &domain.WinningHistory{
			CampaignID:     req.CampaignID,
			OrganizationID: winners[i].OrganizationID,
			WonAt:          now,
		}
		if err := uc.winningHistoryRepo.Create(ctx, history); err != nil {
			return nil, fmt.Errorf("failed to create winning history: %w", err)
		}
	}

	for i := range losers {
		losers[i].MarkAsLost()
		if err := uc.applicationRepo.Update(ctx, &losers[i]); err != nil {
			return nil, fmt.Errorf("failed to update loser: %w", err)
		}
	}

	// 5. 統計情報生成
	statistics := uc.generateStatistics(ctx, winners)

	return &LotteryResult{
		Winners:    winners,
		Losers:     losers,
		Statistics: statistics,
		TotalCount: len(candidates),
		Timestamp:  now,
	}, nil
}

// shuffle はFisher-Yates shuffleアルゴリズムで配列をシャッフル
func (uc *LotteryUseCase) shuffle(applications []domain.Application) []domain.Application {
	// 配列のコピーを作成
	shuffled := make([]domain.Application, len(applications))
	copy(shuffled, applications)

	// 現在時刻をシードとしてランダム生成器を初期化
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Fisher-Yates shuffle
	for i := len(shuffled) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}

	return shuffled
}

// generateStatistics は都道府県別の統計情報を生成
func (uc *LotteryUseCase) generateStatistics(ctx context.Context, winners []domain.Application) map[string]int {
	stats := make(map[string]int)

	for _, winner := range winners {
		org, err := uc.organizationRepo.FindByID(ctx, winner.OrganizationID)
		if err != nil {
			continue
		}
		stats[org.Prefecture]++
	}

	return stats
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
