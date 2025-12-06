package domain

import (
	"time"

	"github.com/google/uuid"
)

type KYC struct {
	ID             uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID         uuid.UUID  `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	Status         KYCStatus  `gorm:"default:'NONE'" json:"status"`
	DocumentType   string     `json:"document_type"`
	DocumentNumber string     `json:"document_number"`
	VerifiedAt     *time.Time `json:"verified_at"`
	RejectedAt     *time.Time `json:"rejected_at"`
	RejectionReason string    `json:"rejection_reason"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (KYC) TableName() string {
	return "kycs"
}

type KYCStatus string

const (
	KYCStatusNone    KYCStatus = "NONE"
	KYCStatusMinimal KYCStatus = "MINIMAL"
	KYCStatusFull    KYCStatus = "FULL"
)


