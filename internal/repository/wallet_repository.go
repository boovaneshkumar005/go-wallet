package repository

import (
	"go-wallet-service/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WalletRepository interface {
	Create(wallet *domain.WalletAccount) error
	GetByUserID(userID uuid.UUID) (*domain.WalletAccount, error)
	Update(wallet *domain.WalletAccount) error
	UpdateBalance(userID uuid.UUID, amount int64) error
}

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) WalletRepository {
	return &walletRepository{db: db}
}

func (r *walletRepository) Create(wallet *domain.WalletAccount) error {
	return r.db.Create(wallet).Error
}

func (r *walletRepository) GetByUserID(userID uuid.UUID) (*domain.WalletAccount, error) {
	var wallet domain.WalletAccount
	if err := r.db.Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepository) Update(wallet *domain.WalletAccount) error {
	return r.db.Save(wallet).Error
}

func (r *walletRepository) UpdateBalance(userID uuid.UUID, amount int64) error {
	return r.db.Model(&domain.WalletAccount{}).
		Where("user_id = ?", userID).
		Update("balance", gorm.Expr("balance + ?", amount)).Error
}


