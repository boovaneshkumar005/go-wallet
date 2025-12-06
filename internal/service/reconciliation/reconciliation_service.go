package reconciliation

import (
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"go-wallet-service/internal/domain"
	"go-wallet-service/internal/repository"
)

type Service struct {
	reconRepo  repository.ReconciliationRepository
	ledgerRepo repository.LedgerRepository
}

func NewReconciliationService(reconRepo repository.ReconciliationRepository, ledgerRepo repository.LedgerRepository) *Service {
	return &Service{
		reconRepo:  reconRepo,
		ledgerRepo: ledgerRepo,
	}
}

type SettlementRecord struct {
	ReferenceID string
	Amount      int64
	Date        time.Time
}

func (s *Service) RunReconciliation(reportDate time.Time) (*domain.ReconciliationReport, error) {
	// Check if report already exists
	existing, _ := s.reconRepo.GetByDate(reportDate)
	if existing != nil {
		return existing, nil
	}

	report := &domain.ReconciliationReport{
		ReportDate:           reportDate,
		TotalSettlementAmount: 0,
		TotalLedgerAmount:    0,
		DiscrepancyAmount:    0,
		Status:               "IN_PROGRESS",
	}

	if err := s.reconRepo.Create(report); err != nil {
		return nil, fmt.Errorf("failed to create report: %w", err)
	}

	// Load settlement file (simulated)
	settlementRecords, err := s.loadSettlementFile(reportDate)
	if err != nil {
		report.Status = "FAILED"
		report.ErrorMessage = err.Error()
		s.reconRepo.Update(report)
		return nil, err
	}

	// Calculate totals
	var totalSettlement int64
	for _, record := range settlementRecords {
		totalSettlement += record.Amount
	}

	// Get ledger entries for the date
	startDate := time.Date(reportDate.Year(), reportDate.Month(), reportDate.Day(), 0, 0, 0, 0, time.UTC)
	_ = startDate.Add(24 * time.Hour) // endDate - reserved for future use
	
	// Get all ledger entries for all users on this date
	// In a real system, you'd query by date range across all users
	var totalLedger int64
	// This is simplified - in production, you'd aggregate from ledger
	// For now, we'll use a placeholder calculation

	// Match records
	matched := 0
	unmatched := 0
	details := make(map[string]interface{})

	for _, settlement := range settlementRecords {
		ledgerEntry, err := s.ledgerRepo.GetByReferenceID(settlement.ReferenceID)
		if err == nil && ledgerEntry != nil && ledgerEntry.Amount == settlement.Amount {
			matched++
		} else {
			unmatched++
		}
	}

	report.TotalSettlementAmount = totalSettlement
	report.TotalLedgerAmount = totalLedger
	report.DiscrepancyAmount = totalSettlement - totalLedger
	report.MatchedCount = matched
	report.UnmatchedCount = unmatched
	report.Details = domain.JSONB(details)
	report.Status = "COMPLETED"

	if err := s.reconRepo.Update(report); err != nil {
		return nil, fmt.Errorf("failed to update report: %w", err)
	}

	return report, nil
}

func (s *Service) loadSettlementFile(date time.Time) ([]SettlementRecord, error) {
	// Simulated settlement file loading
	// In production, this would load from actual settlement file
	filePath := fmt.Sprintf("./settlements/settlement_%s.csv", date.Format("2006-01-02"))
	
	file, err := os.Open(filePath)
	if err != nil {
		// Return empty records if file doesn't exist (for simulation)
		return []SettlementRecord{}, nil
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	var settlementRecords []SettlementRecord
	for i, record := range records {
		if i == 0 {
			continue // Skip header
		}
		if len(record) < 3 {
			continue
		}

		var amount int64
		fmt.Sscanf(record[1], "%d", &amount)
		
		date, err := time.Parse("2006-01-02", record[2])
		if err != nil {
			continue
		}

		settlementRecords = append(settlementRecords, SettlementRecord{
			ReferenceID: record[0],
			Amount:      amount,
			Date:        date,
		})
	}

	return settlementRecords, nil
}

