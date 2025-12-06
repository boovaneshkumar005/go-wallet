package kyc

import (
	"errors"
	"fmt"
	"time"

	"go-wallet-service/internal/domain"
	"go-wallet-service/internal/repository"

	"github.com/google/uuid"
)

type Service struct {
	kycRepo repository.KYCRepository
}

func NewKYCService(kycRepo repository.KYCRepository) *Service {
	return &Service{kycRepo: kycRepo}
}

type UpgradeKYCRequest struct {
	DocumentType   string `json:"document_type"`
	DocumentNumber string `json:"document_number"`
}

func (s *Service) GetKYCStatus(userID uuid.UUID) (*domain.KYC, error) {
	return s.kycRepo.GetByUserID(userID)
}

func (s *Service) UpgradeToMinimal(userID uuid.UUID, req UpgradeKYCRequest) (*domain.KYC, error) {
	kyc, err := s.kycRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("KYC record not found: %w", err)
	}

	if kyc.Status == domain.KYCStatusFull {
		return nil, errors.New("KYC is already at full level")
	}

	kyc.Status = domain.KYCStatusMinimal
	kyc.DocumentType = req.DocumentType
	kyc.DocumentNumber = req.DocumentNumber

	if err := s.kycRepo.Update(kyc); err != nil {
		return nil, fmt.Errorf("failed to update KYC: %w", err)
	}

	return kyc, nil
}

func (s *Service) UpgradeToFull(userID uuid.UUID, req UpgradeKYCRequest) (*domain.KYC, error) {
	kyc, err := s.kycRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("KYC record not found: %w", err)
	}

	if kyc.Status != domain.KYCStatusMinimal {
		return nil, errors.New("must upgrade to minimal KYC first")
	}

	now := time.Now()
	kyc.Status = domain.KYCStatusFull
	kyc.DocumentType = req.DocumentType
	kyc.DocumentNumber = req.DocumentNumber
	kyc.VerifiedAt = &now

	if err := s.kycRepo.Update(kyc); err != nil {
		return nil, fmt.Errorf("failed to update KYC: %w", err)
	}

	return kyc, nil
}

func (s *Service) RejectKYC(userID uuid.UUID, reason string) error {
	kyc, err := s.kycRepo.GetByUserID(userID)
	if err != nil {
		return fmt.Errorf("KYC record not found: %w", err)
	}

	now := time.Now()
	kyc.RejectedAt = &now
	kyc.RejectionReason = reason
	kyc.Status = domain.KYCStatusNone

	return s.kycRepo.Update(kyc)
}


