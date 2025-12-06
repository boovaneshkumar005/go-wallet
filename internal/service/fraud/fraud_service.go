package fraud

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-wallet-service/internal/config"
	"go-wallet-service/internal/domain"
	"go-wallet-service/internal/repository"
	"go-wallet-service/pkg/redis"

	"github.com/google/uuid"
)

type Service struct {
	fraudRepo   repository.FraudRepository
	redisClient *redis.Client
	config      *config.Config
}

func NewFraudService(fraudRepo repository.FraudRepository, redisClient *redis.Client, cfg *config.Config) *Service {
	return &Service{
		fraudRepo:   fraudRepo,
		redisClient: redisClient,
		config:      cfg,
	}
}

type CheckTransactionRequest struct {
	UserID uuid.UUID
	Amount int64
}

func (s *Service) CheckTransaction(ctx context.Context, req CheckTransactionRequest) error {
	// Check if user is blocked
	blocks, err := s.fraudRepo.GetActiveBlocks(req.UserID)
	if err != nil {
		return fmt.Errorf("failed to check blocks: %w", err)
	}
	if len(blocks) > 0 {
		return errors.New("user account is blocked due to fraud detection")
	}

	// Check transaction count per minute
	key := fmt.Sprintf("txn_count:%s:%d", req.UserID.String(), time.Now().Unix()/60)
	count, err := s.redisClient.Incr(ctx, key)
	if err != nil {
		return fmt.Errorf("failed to check transaction count: %w", err)
	}
	if count == 1 {
		s.redisClient.Expire(ctx, key, time.Minute)
	}
	if count > int64(s.config.Fraud.MaxTxnPerMinute) {
		// Create fraud flag
		s.fraudRepo.Create(&domain.FraudFlag{
			UserID:    req.UserID,
			FlagType:  "TRANSACTION_LIMIT_EXCEEDED",
			Reason:    fmt.Sprintf("Exceeded %d transactions per minute", s.config.Fraud.MaxTxnPerMinute),
			Severity:  "HIGH",
			IsBlocked: true,
		})
		return errors.New("transaction limit exceeded")
	}

	// Check max amount per transaction
	if req.Amount > int64(s.config.Fraud.MaxAmountPerTxn) {
		s.fraudRepo.Create(&domain.FraudFlag{
			UserID:   req.UserID,
			FlagType: "AMOUNT_EXCEEDED",
			Reason:   fmt.Sprintf("Transaction amount %d exceeds maximum %d", req.Amount, s.config.Fraud.MaxAmountPerTxn),
			Severity: "MEDIUM",
		})
		return errors.New("transaction amount exceeds maximum allowed")
	}

	return nil
}

func (s *Service) RecordFailure(ctx context.Context, userID uuid.UUID, reason string) error {
	key := fmt.Sprintf("failure_count:%s", userID.String())
	count, err := s.redisClient.Incr(ctx, key)
	if err != nil {
		return err
	}
	if count == 1 {
		s.redisClient.Expire(ctx, key, time.Duration(s.config.Fraud.FailureBlockDurationMinutes)*time.Minute)
	}

	if count >= int64(s.config.Fraud.MaxFailures) {
		blockedUntil := time.Now().Add(time.Duration(s.config.Fraud.FailureBlockDurationMinutes) * time.Minute)
		s.fraudRepo.Create(&domain.FraudFlag{
			UserID:       userID,
			FlagType:     "REPEATED_FAILURES",
			Reason:       fmt.Sprintf("Exceeded %d failures", s.config.Fraud.MaxFailures),
			Severity:     "HIGH",
			IsBlocked:    true,
			BlockedUntil: &blockedUntil,
		})
		return errors.New("account blocked due to repeated failures")
	}

	return nil
}

func (s *Service) CheckKYCStatus(userID uuid.UUID, kycStatus domain.KYCStatus) error {
	if kycStatus == domain.KYCStatusNone {
		s.fraudRepo.Create(&domain.FraudFlag{
			UserID:   userID,
			FlagType: "SUSPICIOUS_KYC_ACTION",
			Reason:   "Transaction attempted with NONE KYC status",
			Severity: "LOW",
		})
	}
	return nil
}
