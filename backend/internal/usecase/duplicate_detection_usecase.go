package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/NakajiZaiLFC/musubie-net/internal/domain"
	"github.com/texttheater/golang-levenshtein/levenshtein"
)

// DuplicateDetectionUseCase は重複判定のユースケース
type DuplicateDetectionUseCase struct {
	applicationRepo  ApplicationRepository
	organizationRepo OrganizationRepository
}

// NewDuplicateDetectionUseCase は新しいDuplicateDetectionUseCaseを作成
func NewDuplicateDetectionUseCase(
	applicationRepo ApplicationRepository,
	organizationRepo OrganizationRepository,
) *DuplicateDetectionUseCase {
	return &DuplicateDetectionUseCase{
		applicationRepo:  applicationRepo,
		organizationRepo: organizationRepo,
	}
}

// DetectDuplicates は案件の全応募について重複判定を実行
func (uc *DuplicateDetectionUseCase) DetectDuplicates(ctx context.Context, campaignID string) error {
	// 1. 対象案件の全応募取得
	applications, err := uc.applicationRepo.FindByCampaignID(ctx, campaignID)
	if err != nil {
		return fmt.Errorf("failed to get applications: %w", err)
	}

	// 2. 各応募の組織情報を取得してマップに格納
	orgMap := make(map[string]*domain.Organization)
	for _, app := range applications {
		if _, exists := orgMap[app.OrganizationID]; !exists {
			org, err := uc.organizationRepo.FindByID(ctx, app.OrganizationID)
			if err != nil {
				continue // 組織が見つからない場合はスキップ
			}
			orgMap[app.OrganizationID] = org
		}
	}

	// 3. 重複チェック
	for i := 0; i < len(applications); i++ {
		for j := i + 1; j < len(applications); j++ {
			app1 := &applications[i]
			app2 := &applications[j]

			org1 := orgMap[app1.OrganizationID]
			org2 := orgMap[app2.OrganizationID]

			if org1 == nil || org2 == nil {
				continue
			}

			// 重複判定
			isDup, reason := uc.isDuplicate(org1, org2)
			if isDup {
				app1.MarkAsDuplicate(reason)
				app2.MarkAsDuplicate(reason)

				// 更新
				uc.applicationRepo.Update(ctx, app1)
				uc.applicationRepo.Update(ctx, app2)
			}
		}
	}

	return nil
}

// isDuplicate は2つの組織が重複しているかを判定
func (uc *DuplicateDetectionUseCase) isDuplicate(org1, org2 *domain.Organization) (bool, string) {
	// 条件1: 代表者名 AND メールアドレス
	if org1.RepresentativeName == org2.RepresentativeName && org1.Email == org2.Email {
		return true, fmt.Sprintf("重複疑い: 代表者名とメールアドレスが一致 (%s, %s)", org1.RepresentativeName, org1.Email)
	}

	// 条件2: 代表者名 AND 団体名（類似度チェック）
	if org1.RepresentativeName == org2.RepresentativeName {
		similarity := uc.similarityScore(org1.Name, org2.Name)
		if similarity > 0.85 {
			return true, fmt.Sprintf("重複疑い: 代表者名と団体名が類似 (%s, 類似度: %.2f)", org1.RepresentativeName, similarity)
		}
	}

	// 条件3: メールアドレス AND 団体名（類似度チェック）
	if org1.Email == org2.Email {
		similarity := uc.similarityScore(org1.Name, org2.Name)
		if similarity > 0.85 {
			return true, fmt.Sprintf("重複疑い: メールアドレスと団体名が類似 (%s, 類似度: %.2f)", org1.Email, similarity)
		}
	}

	return false, ""
}

// similarityScore はLevenshtein距離による類似度を計算
func (uc *DuplicateDetectionUseCase) similarityScore(str1, str2 string) float64 {
	str1 = strings.ToLower(str1)
	str2 = strings.ToLower(str2)

	distance := levenshtein.DistanceForStrings([]rune(str1), []rune(str2), levenshtein.DefaultOptions)
	maxLen := float64(max(len([]rune(str1)), len([]rune(str2))))

	if maxLen == 0 {
		return 1.0
	}

	return 1.0 - float64(distance)/maxLen
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
