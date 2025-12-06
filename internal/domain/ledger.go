package domain

import (
	"time"

	"github.com/google/uuid"
)

type LedgerEntry struct {
	ID              uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID   `gorm:"type:uuid;not null;index" json:"user_id"`
	Amount          int64       `gorm:"not null" json:"amount"` // Amount in paise
	DebitAccount    string      `gorm:"not null" json:"debit_account"`
	CreditAccount   string      `gorm:"not null" json:"credit_account"`
	TransactionType LedgerType  `gorm:"not null;index" json:"transaction_type"`
	Status          LedgerStatus `gorm:"default:'PENDING';index" json:"status"`
	IdempotencyKey  string      `gorm:"uniqueIndex" json:"idempotency_key"`
	ReferenceID     string      `gorm:"index" json:"reference_id"`
	Metadata        JSONB       `gorm:"type:jsonb" json:"metadata"`
	CreatedAt       time.Time   `gorm:"index" json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

func (LedgerEntry) TableName() string {
	return "wallet_ledger"
}

type LedgerType string

const (
	LedgerTypeDeposit  LedgerType = "DEPOSIT"
	LedgerTypeWithdraw LedgerType = "WITHDRAW"
	LedgerTypeTransfer LedgerType = "TRANSFER"
	LedgerTypePayment  LedgerType = "PAYMENT"
	LedgerTypeRefund   LedgerType = "REFUND"
)

type LedgerStatus string

const (
	LedgerStatusPending LedgerStatus = "PENDING"
	LedgerStatusSuccess LedgerStatus = "SUCCESS"
	LedgerStatusFailed  LedgerStatus = "FAILED"
)

