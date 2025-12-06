package domain

import (
	"time"

	"github.com/google/uuid"
)

type IdempotencyKey struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Key         string    `gorm:"uniqueIndex;not null" json:"key"`
	UserID      *uuid.UUID `gorm:"type:uuid" json:"user_id"`
	RequestHash string    `json:"request_hash"`
	ResponseBody []byte   `gorm:"type:bytea" json:"-"`
	StatusCode  int       `json:"status_code"`
	ExpiresAt   time.Time `gorm:"index" json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

func (IdempotencyKey) TableName() string {
	return "idempotency_keys"
}


