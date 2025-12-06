package repository

import (
	"go-wallet-service/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditRepository interface {
	Create(log *domain.AuditLog) error
	GetByUserID(userID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error)
	GetByAction(action string, limit, offset int) ([]*domain.AuditLog, error)
}

type auditRepository struct {
	db *gorm.DB
}

func NewAuditRepository(db *gorm.DB) AuditRepository {
	return &auditRepository{db: db}
}

func (r *auditRepository) Create(log *domain.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *auditRepository) GetByUserID(userID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error) {
	var logs []*domain.AuditLog
	if err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *auditRepository) GetByAction(action string, limit, offset int) ([]*domain.AuditLog, error) {
	var logs []*domain.AuditLog
	if err := r.db.Where("action = ?", action).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}


