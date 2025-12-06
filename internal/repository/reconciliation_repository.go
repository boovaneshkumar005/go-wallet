package repository

import (
	"time"

	"go-wallet-service/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReconciliationRepository interface {
	Create(report *domain.ReconciliationReport) error
	GetByID(id uuid.UUID) (*domain.ReconciliationReport, error)
	GetByDate(date time.Time) (*domain.ReconciliationReport, error)
	Update(report *domain.ReconciliationReport) error
}

type reconciliationRepository struct {
	db *gorm.DB
}

func NewReconciliationRepository(db *gorm.DB) ReconciliationRepository {
	return &reconciliationRepository{db: db}
}

func (r *reconciliationRepository) Create(report *domain.ReconciliationReport) error {
	return r.db.Create(report).Error
}

func (r *reconciliationRepository) GetByID(id uuid.UUID) (*domain.ReconciliationReport, error) {
	var report domain.ReconciliationReport
	if err := r.db.Where("id = ?", id).First(&report).Error; err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *reconciliationRepository) GetByDate(date time.Time) (*domain.ReconciliationReport, error) {
	var report domain.ReconciliationReport
	if err := r.db.Where("report_date = ?", date.Format("2006-01-02")).First(&report).Error; err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *reconciliationRepository) Update(report *domain.ReconciliationReport) error {
	return r.db.Save(report).Error
}


