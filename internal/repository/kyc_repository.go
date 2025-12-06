package repository

import (
	"go-wallet-service/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type KYCRepository interface {
	Create(kyc *domain.KYC) error
	GetByUserID(userID uuid.UUID) (*domain.KYC, error)
	Update(kyc *domain.KYC) error
}

type kycRepository struct {
	db *gorm.DB
}

func NewKYCRepository(db *gorm.DB) KYCRepository {
	return &kycRepository{db: db}
}

func (r *kycRepository) Create(kyc *domain.KYC) error {
	return r.db.Create(kyc).Error
}

func (r *kycRepository) GetByUserID(userID uuid.UUID) (*domain.KYC, error) {
	var kyc domain.KYC
	if err := r.db.Where("user_id = ?", userID).First(&kyc).Error; err != nil {
		return nil, err
	}
	return &kyc, nil
}

func (r *kycRepository) Update(kyc *domain.KYC) error {
	return r.db.Save(kyc).Error
}


