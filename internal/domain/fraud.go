package domain

import (
	"time"

	"github.com/google/uuid"
)

type FraudFlag struct {
	ID           uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	FlagType     string     `gorm:"not null;index" json:"flag_type"`
	Reason       string     `gorm:"not null" json:"reason"`
	Severity     string     `gorm:"default:'LOW';index" json:"severity"`
	IsBlocked    bool       `gorm:"default:false;index" json:"is_blocked"`
	BlockedUntil *time.Time `gorm:"index" json:"blocked_until"`
	Metadata     JSONB      `gorm:"type:jsonb" json:"metadata"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (FraudFlag) TableName() string {
	return "fraud_flags"
}
