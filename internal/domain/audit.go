package domain

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID        *uuid.UUID `gorm:"type:uuid;index" json:"user_id"`
	Action        string    `gorm:"not null;index" json:"action"`
	ResourceType  string    `gorm:"index" json:"resource_type"`
	ResourceID    string    `json:"resource_id"`
	IPAddress     string    `json:"ip_address"`
	UserAgent     string    `json:"user_agent"`
	RequestBody   JSONB     `gorm:"type:jsonb" json:"request_body"`
	ResponseStatus int      `json:"response_status"`
	ErrorMessage  string    `json:"error_message"`
	Metadata      JSONB     `gorm:"type:jsonb" json:"metadata"`
	CreatedAt     time.Time `gorm:"index" json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}

