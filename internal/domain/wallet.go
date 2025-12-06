package domain

import (
	"time"

	"github.com/google/uuid"
)

type WalletAccount struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	Balance   int64     `gorm:"default:0;check:balance >= 0" json:"balance"` // Balance in paise
	Currency  string    `gorm:"default:'INR'" json:"currency"`
	Status    string    `gorm:"default:'ACTIVE'" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (WalletAccount) TableName() string {
	return "wallet_accounts"
}

type WalletStatus string

const (
	WalletStatusActive  WalletStatus = "ACTIVE"
	WalletStatusFrozen  WalletStatus = "FROZEN"
	WalletStatusClosed  WalletStatus = "CLOSED"
)


