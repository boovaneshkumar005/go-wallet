package ledger

import (
	"errors"
	"fmt"

	"go-wallet-service/internal/domain"
	"go-wallet-service/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	ledgerRepo repository.LedgerRepository
	walletRepo repository.WalletRepository
	db         *gorm.DB
}

func NewLedgerService(ledgerRepo repository.LedgerRepository, walletRepo repository.WalletRepository, db *gorm.DB) *Service {
	return &Service{
		ledgerRepo: ledgerRepo,
		walletRepo: walletRepo,
		db:         db,
	}
}

type CreateLedgerEntryRequest struct {
	UserID          uuid.UUID
	Amount          int64
	DebitAccount    string
	CreditAccount   string
	TransactionType domain.LedgerType
	IdempotencyKey  string
	ReferenceID     string
	Metadata        domain.JSONB
}

func (s *Service) CreateEntry(req CreateLedgerEntryRequest) (*domain.LedgerEntry, error) {
	// Check idempotency
	if req.IdempotencyKey != "" {
		existing, _ := s.ledgerRepo.GetByIdempotencyKey(req.IdempotencyKey)
		if existing != nil {
			return existing, nil
		}
	}

	entry := &domain.LedgerEntry{
		UserID:          req.UserID,
		Amount:          req.Amount,
		DebitAccount:    req.DebitAccount,
		CreditAccount:   req.CreditAccount,
		TransactionType: req.TransactionType,
		Status:          domain.LedgerStatusPending,
		IdempotencyKey:  req.IdempotencyKey,
		ReferenceID:     req.ReferenceID,
		Metadata:        req.Metadata,
	}

	// Use transaction for ACID compliance
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(entry).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create ledger entry: %w", err)
	}

	// Update wallet balance if needed
	if req.CreditAccount == "WALLET" {
		if err := tx.Model(&domain.WalletAccount{}).
			Where("user_id = ?", req.UserID).
			Update("balance", gorm.Expr("balance + ?", req.Amount)).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to update wallet balance: %w", err)
		}
	} else if req.DebitAccount == "WALLET" {
		// Check balance before debiting
		wallet, err := s.walletRepo.GetByUserID(req.UserID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("wallet not found: %w", err)
		}
		if wallet.Balance < req.Amount {
			tx.Rollback()
			return nil, errors.New("insufficient balance")
		}
		if err := tx.Model(&domain.WalletAccount{}).
			Where("user_id = ?", req.UserID).
			Update("balance", gorm.Expr("balance - ?", req.Amount)).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to update wallet balance: %w", err)
		}
	}

	// Mark entry as success
	entry.Status = domain.LedgerStatusSuccess
	if err := tx.Save(entry).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update ledger entry status: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return entry, nil
}

func (s *Service) MarkFailed(entryID uuid.UUID) error {
	return s.ledgerRepo.UpdateStatus(entryID, domain.LedgerStatusFailed)
}

func (s *Service) GetUserLedger(userID uuid.UUID, limit, offset int) ([]*domain.LedgerEntry, error) {
	return s.ledgerRepo.GetByUserID(userID, limit, offset)
}


