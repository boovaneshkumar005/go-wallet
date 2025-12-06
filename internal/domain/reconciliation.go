package domain

import (
	"time"

	"github.com/google/uuid"
)

type ReconciliationReport struct {
	ID                   uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ReportDate           time.Time `gorm:"type:date;not null;index" json:"report_date"`
	TotalSettlementAmount int64    `gorm:"not null" json:"total_settlement_amount"`
	TotalLedgerAmount    int64    `gorm:"not null" json:"total_ledger_amount"`
	DiscrepancyAmount    int64    `gorm:"not null" json:"discrepancy_amount"`
	MatchedCount         int      `gorm:"default:0" json:"matched_count"`
	UnmatchedCount       int      `gorm:"default:0" json:"unmatched_count"`
	Status               string   `gorm:"default:'PENDING';index" json:"status"`
	Details              JSONB    `gorm:"type:jsonb" json:"details"`
	ErrorMessage         string   `json:"error_message"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func (ReconciliationReport) TableName() string {
	return "reconciliation_reports"
}

