package audit

import (
	"go-wallet-service/internal/domain"
	"go-wallet-service/internal/repository"

	"github.com/google/uuid"
)

type Service struct {
	auditRepo repository.AuditRepository
}

func NewAuditService(auditRepo repository.AuditRepository) *Service {
	return &Service{auditRepo: auditRepo}
}

type CreateAuditLogRequest struct {
	UserID         *uuid.UUID
	Action         string
	ResourceType   string
	ResourceID     string
	IPAddress      string
	UserAgent      string
	RequestBody    domain.JSONB
	ResponseStatus int
	ErrorMessage   string
	Metadata       domain.JSONB
}

func (s *Service) Log(req CreateAuditLogRequest) error {
	log := &domain.AuditLog{
		UserID:         req.UserID,
		Action:         req.Action,
		ResourceType:   req.ResourceType,
		ResourceID:     req.ResourceID,
		IPAddress:      req.IPAddress,
		UserAgent:      req.UserAgent,
		RequestBody:    req.RequestBody,
		ResponseStatus: req.ResponseStatus,
		ErrorMessage:   req.ErrorMessage,
		Metadata:       req.Metadata,
	}

	return s.auditRepo.Create(log)
}

func (s *Service) GetUserLogs(userID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error) {
	return s.auditRepo.GetByUserID(userID, limit, offset)
}
