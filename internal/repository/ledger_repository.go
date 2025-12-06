package repository

import (
	"time"

	"go-wallet-service/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LedgerRepository interface {
	Create(entry *domain.LedgerEntry) error
	GetByID(id uuid.UUID) (*domain.LedgerEntry, error)
	GetByUserID(userID uuid.UUID, limit, offset int) ([]*domain.LedgerEntry, error)
	GetByReferenceID(referenceID string) (*domain.LedgerEntry, error)
	GetByIdempotencyKey(key string) (*domain.LedgerEntry, error)
	GetByDateRange(userID uuid.UUID, startDate, endDate time.Time) ([]*domain.LedgerEntry, error)
	UpdateStatus(id uuid.UUID, status domain.LedgerStatus) error
	GetTotalByType(userID uuid.UUID, transactionType domain.LedgerType, startDate, endDate time.Time) (int64, error)
}

type ledgerRepository struct {
	db *gorm.DB
}

func NewLedgerRepository(db *gorm.DB) LedgerRepository {
	return &ledgerRepository{db: db}
}

func (r *ledgerRepository) Create(entry *domain.LedgerEntry) error {
	return r.db.Create(entry).Error
}

func (r *ledgerRepository) GetByID(id uuid.UUID) (*domain.LedgerEntry, error) {
	var entry domain.LedgerEntry
	if err := r.db.Where("id = ?", id).First(&entry).Error; err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *ledgerRepository) GetByUserID(userID uuid.UUID, limit, offset int) ([]*domain.LedgerEntry, error) {
	var entries []*domain.LedgerEntry
	if err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&entries).Error; err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *ledgerRepository) GetByReferenceID(referenceID string) (*domain.LedgerEntry, error) {
	var entry domain.LedgerEntry
	if err := r.db.Where("reference_id = ?", referenceID).First(&entry).Error; err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *ledgerRepository) GetByIdempotencyKey(key string) (*domain.LedgerEntry, error) {
	var entry domain.LedgerEntry
	if err := r.db.Where("idempotency_key = ?", key).First(&entry).Error; err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *ledgerRepository) GetByDateRange(userID uuid.UUID, startDate, endDate time.Time) ([]*domain.LedgerEntry, error) {
	var entries []*domain.LedgerEntry
	if err := r.db.Where("user_id = ? AND created_at >= ? AND created_at <= ?", userID, startDate, endDate).
		Order("created_at DESC").
		Find(&entries).Error; err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *ledgerRepository) UpdateStatus(id uuid.UUID, status domain.LedgerStatus) error {
	return r.db.Model(&domain.LedgerEntry{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *ledgerRepository) GetTotalByType(userID uuid.UUID, transactionType domain.LedgerType, startDate, endDate time.Time) (int64, error) {
	var total int64
	if err := r.db.Model(&domain.LedgerEntry{}).
		Where("user_id = ? AND transaction_type = ? AND status = ? AND created_at >= ? AND created_at <= ?",
			userID, transactionType, domain.LedgerStatusSuccess, startDate, endDate).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}
