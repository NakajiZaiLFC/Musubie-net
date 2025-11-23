package service

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/NakajiZaiLFC/musubie-net/internal/domain"
)

// CSVService はCSV入出力のサービス
type CSVService struct{}

// NewCSVService は新しいCSVServiceを作成
func NewCSVService() *CSVService {
	return &CSVService{}
}

// ImportOrganizationsCSV はGrantwill形式のCSVから団体情報を読み込む
func (s *CSVService) ImportOrganizationsCSV(reader io.Reader) ([]domain.Organization, error) {
	csvReader := csv.NewReader(reader)

	// ヘッダー読み取り
	headers, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	// 期待されるヘッダー
	expectedHeaders := []string{"団体名", "代表者名", "メールアドレス", "電話番号", "住所", "都道府県"}
	if !s.validateHeaders(headers, expectedHeaders) {
		return nil, domain.ErrCSVHeaderMismatch
	}

	var organizations []domain.Organization
	rowNum := 1

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV row %d: %w", rowNum, err)
		}

		rowNum++

		if len(row) < 6 {
			return nil, fmt.Errorf("invalid row %d: expected 6 columns, got %d", rowNum, len(row))
		}

		org := domain.Organization{
			Name:               strings.TrimSpace(row[0]),
			RepresentativeName: strings.TrimSpace(row[1]),
			Email:              strings.TrimSpace(row[2]),
			Phone:              strings.TrimSpace(row[3]),
			Address:            strings.TrimSpace(row[4]),
			Prefecture:         strings.TrimSpace(row[5]),
		}

		// バリデーション
		if err := org.Validate(); err != nil {
			return nil, fmt.Errorf("validation error at row %d: %w", rowNum, err)
		}

		organizations = append(organizations, org)
	}

	return organizations, nil
}

// ExportWinnersCSV は当選者リストをGrantwill形式のCSVに出力
func (s *CSVService) ExportWinnersCSV(
	writer io.Writer,
	applications []domain.Application,
	organizations map[string]*domain.Organization,
	campaignID string,
) error {
	csvWriter := csv.NewWriter(writer)
	defer csvWriter.Flush()

	// ヘッダー書き込み
	headers := []string{
		"案件ID",
		"団体ID",
		"団体名",
		"代表者名",
		"メールアドレス",
		"都道府県",
		"結果",
		"抽選日時",
	}
	if err := csvWriter.Write(headers); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	// データ書き込み
	for _, app := range applications {
		org, ok := organizations[app.OrganizationID]
		if !ok {
			continue
		}

		result := "落選"
		if app.Status == domain.ApplicationStatusWon {
			result = "当選"
		}

		lotteryTime := ""
		if app.LotteryAt != nil {
			lotteryTime = app.LotteryAt.Format("2006-01-02 15:04:05")
		}

		row := []string{
			campaignID,
			app.OrganizationID,
			org.Name,
			org.RepresentativeName,
			org.Email,
			org.Prefecture,
			result,
			lotteryTime,
		}

		if err := csvWriter.Write(row); err != nil {
			return fmt.Errorf("failed to write CSV row: %w", err)
		}
	}

	return nil
}

// ExportApplicationsCSV は全応募データをCSVに出力
func (s *CSVService) ExportApplicationsCSV(
	writer io.Writer,
	applications []domain.Application,
	organizations map[string]*domain.Organization,
) error {
	csvWriter := csv.NewWriter(writer)
	defer csvWriter.Flush()

	// ヘッダー書き込み
	headers := []string{
		"応募ID",
		"案件ID",
		"団体ID",
		"団体名",
		"代表者名",
		"メールアドレス",
		"都道府県",
		"ステータス",
		"重複疑い",
		"過去当選除外",
		"ブラックリスト",
		"応募日時",
	}
	if err := csvWriter.Write(headers); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	// データ書き込み
	for _, app := range applications {
		org, ok := organizations[app.OrganizationID]
		if !ok {
			continue
		}

		row := []string{
			app.ID,
			app.CampaignID,
			app.OrganizationID,
			org.Name,
			org.RepresentativeName,
			org.Email,
			org.Prefecture,
			string(app.Status),
			boolToString(app.IsDuplicate),
			boolToString(app.IsPastWinnerExcluded),
			boolToString(app.IsBlacklisted),
			app.AppliedAt.Format("2006-01-02 15:04:05"),
		}

		if err := csvWriter.Write(row); err != nil {
			return fmt.Errorf("failed to write CSV row: %w", err)
		}
	}

	return nil
}

// validateHeaders はCSVヘッダーの検証
func (s *CSVService) validateHeaders(actual, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}

	for i := range expected {
		if strings.TrimSpace(actual[i]) != expected[i] {
			return false
		}
	}

	return true
}

// boolToString はbool値を文字列に変換
func boolToString(b bool) string {
	if b {
		return "はい"
	}
	return "いいえ"
}
