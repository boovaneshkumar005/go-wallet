package repository

import (
	"time"

	"go-wallet-service/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FraudRepository interface {
	Create(flag *domain.FraudFlag) error
	GetByUserID(userID uuid.UUID) ([]*domain.FraudFlag, error)
	GetActiveBlocks(userID uuid.UUID) ([]*domain.FraudFlag, error)
	CountByUserIDAndType(userID uuid.UUID, flagType string, minutes int) (int64, error)
}

type fraudRepository struct {
	db *gorm.DB
}

func NewFraudRepository(db *gorm.DB) FraudRepository {
	return &fraudRepository{db: db}
}

func (r *fraudRepository) Create(flag *domain.FraudFlag) error {
	return r.db.Create(flag).Error
}

func (r *fraudRepository) GetByUserID(userID uuid.UUID) ([]*domain.FraudFlag, error) {
	var flags []*domain.FraudFlag
	if err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&flags).Error; err != nil {
		return nil, err
	}
	return flags, nil
}

func (r *fraudRepository) GetActiveBlocks(userID uuid.UUID) ([]*domain.FraudFlag, error) {
	var flags []*domain.FraudFlag
	now := time.Now()
	if err := r.db.Where("user_id = ? AND is_blocked = ? AND (blocked_until IS NULL OR blocked_until > ?)", userID, true, now).
		Find(&flags).Error; err != nil {
		return nil, err
	}
	return flags, nil
}

func (r *fraudRepository) CountByUserIDAndType(userID uuid.UUID, flagType string, minutes int) (int64, error) {
	var count int64
	if err := r.db.Model(&domain.FraudFlag{}).
		Where("user_id = ? AND flag_type = ? AND created_at > NOW() - INTERVAL '? minutes'", userID, flagType, minutes).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

