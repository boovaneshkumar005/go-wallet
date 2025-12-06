package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"go-wallet-service/pkg/redis"
)

type Service struct {
	redisClient *redis.Client
	ttl         time.Duration
}

func NewIdempotencyService(redisClient *redis.Client, ttlHours int) *Service {
	return &Service{
		redisClient: redisClient,
		ttl:         time.Duration(ttlHours) * time.Hour,
	}
}

func (s *Service) GenerateKey(userID, endpoint string, body interface{}) string {
	bodyBytes, _ := json.Marshal(body)
	hash := sha256.Sum256(append([]byte(fmt.Sprintf("%s:%s", userID, endpoint)), bodyBytes...))
	return hex.EncodeToString(hash[:])
}

func (s *Service) CheckAndSet(ctx context.Context, key string) (bool, error) {
	exists, err := s.redisClient.Exists(ctx, key)
	if err != nil {
		return false, err
	}

	if exists {
		return true, nil // Key already exists
	}

	// Set the key with TTL
	ok, err := s.redisClient.SetNX(ctx, key, "1", s.ttl)
	if err != nil {
		return false, err
	}

	return !ok, nil // Returns true if key was already set
}

func (s *Service) MarkComplete(ctx context.Context, key string, response interface{}) error {
	responseBytes, err := json.Marshal(response)
	if err != nil {
		return err
	}
	return s.redisClient.Set(ctx, key, string(responseBytes), s.ttl)
}

func (s *Service) GetResponse(ctx context.Context, key string) (string, error) {
	return s.redisClient.Get(ctx, key)
}


