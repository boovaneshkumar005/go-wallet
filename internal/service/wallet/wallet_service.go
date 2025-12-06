package wallet

import (
	"errors"
	"fmt"

	"go-wallet-service/internal/domain"
	"go-wallet-service/internal/repository"
	"go-wallet-service/internal/service/ledger"

	"github.com/google/uuid"
)

type Service struct {
	walletRepo repository.WalletRepository
	ledgerSvc  *ledger.Service
}

func NewWalletService(walletRepo repository.WalletRepository, ledgerSvc *ledger.Service) *Service {
	return &Service{
		walletRepo: walletRepo,
		ledgerSvc:  ledgerSvc,
	}
}

func (s *Service) GetWallet(userID uuid.UUID) (*domain.WalletAccount, error) {
	wallet, err := s.walletRepo.GetByUserID(userID)
	if err != nil {
		// Create wallet if it doesn't exist
		wallet = &domain.WalletAccount{
			UserID:   userID,
			Balance:  0,
			Currency: "INR",
			Status:   string(domain.WalletStatusActive),
		}
		if err := s.walletRepo.Create(wallet); err != nil {
			return nil, fmt.Errorf("failed to create wallet: %w", err)
		}
	}
	return wallet, nil
}

func (s *Service) CreditUser(userID uuid.UUID, amount int64, idempotencyKey, referenceID string, metadata domain.JSONB) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	_, err := s.ledgerSvc.CreateEntry(ledger.CreateLedgerEntryRequest{
		UserID:          userID,
		Amount:          amount,
		DebitAccount:    "EXTERNAL",
		CreditAccount:   "WALLET",
		TransactionType: domain.LedgerTypeDeposit,
		IdempotencyKey:  idempotencyKey,
		ReferenceID:     referenceID,
		Metadata:        metadata,
	})

	return err
}

func (s *Service) DebitUser(userID uuid.UUID, amount int64, idempotencyKey, referenceID string, metadata domain.JSONB) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	_, err := s.ledgerSvc.CreateEntry(ledger.CreateLedgerEntryRequest{
		UserID:          userID,
		Amount:          amount,
		DebitAccount:    "WALLET",
		CreditAccount:   "EXTERNAL",
		TransactionType: domain.LedgerTypeWithdraw,
		IdempotencyKey:  idempotencyKey,
		ReferenceID:     referenceID,
		Metadata:        metadata,
	})

	return err
}

func (s *Service) Transfer(fromUserID, toUserID uuid.UUID, amount int64, idempotencyKey, referenceID string, metadata domain.JSONB) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	// Create debit entry for sender
	_, err := s.ledgerSvc.CreateEntry(ledger.CreateLedgerEntryRequest{
		UserID:          fromUserID,
		Amount:          amount,
		DebitAccount:    "WALLET",
		CreditAccount:   "WALLET",
		TransactionType: domain.LedgerTypeTransfer,
		IdempotencyKey:  idempotencyKey + ":debit",
		ReferenceID:     referenceID,
		Metadata:        metadata,
	})
	if err != nil {
		return fmt.Errorf("failed to debit sender: %w", err)
	}

	// Create credit entry for receiver
	_, err = s.ledgerSvc.CreateEntry(ledger.CreateLedgerEntryRequest{
		UserID:          toUserID,
		Amount:          amount,
		DebitAccount:    "WALLET",
		CreditAccount:   "WALLET",
		TransactionType: domain.LedgerTypeTransfer,
		IdempotencyKey:  idempotencyKey + ":credit",
		ReferenceID:     referenceID,
		Metadata:        metadata,
	})
	if err != nil {
		return fmt.Errorf("failed to credit receiver: %w", err)
	}

	return nil
}


