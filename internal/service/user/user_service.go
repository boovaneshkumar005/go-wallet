package user

import (
	"errors"
	"fmt"

	"go-wallet-service/internal/domain"
	"go-wallet-service/internal/repository"
	"go-wallet-service/pkg/jwt"
	"go-wallet-service/pkg/password"

	"github.com/google/uuid"
)

type Service struct {
	userRepo repository.UserRepository
	kycRepo  repository.KYCRepository
	jwtSvc   *jwt.JWTService
}

func NewUserService(userRepo repository.UserRepository, kycRepo repository.KYCRepository, jwtSvc *jwt.JWTService) *Service {
	return &Service{
		userRepo: userRepo,
		kycRepo:  kycRepo,
		jwtSvc:   jwtSvc,
	}
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	FullName string `json:"full_name" binding:"required"`
	Phone    string `json:"phone"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string       `json:"token"`
	User  *domain.User `json:"user"`
}

func (s *Service) Register(req RegisterRequest) (*domain.User, error) {
	// Check if user already exists
	existing, _ := s.userRepo.GetByEmail(req.Email)
	if existing != nil {
		return nil, errors.New("user already exists")
	}

	// Hash password
	hashedPassword, err := password.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &domain.User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		Phone:        req.Phone,
		Status:       string(domain.UserStatusActive),
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Create default KYC record
	kyc := &domain.KYC{
		UserID: user.ID,
		Status:  domain.KYCStatusNone,
	}
	if err := s.kycRepo.Create(kyc); err != nil {
		return nil, fmt.Errorf("failed to create KYC record: %w", err)
	}

	return user, nil
}

func (s *Service) Login(req LoginRequest) (*LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if !password.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, errors.New("invalid credentials")
	}

	if user.Status != string(domain.UserStatusActive) {
		return nil, errors.New("account is not active")
	}

	token, err := s.jwtSvc.GenerateToken(user.ID, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &LoginResponse{
		Token: token,
		User:  user,
	}, nil
}

func (s *Service) GetUser(userID uuid.UUID) (*domain.User, error) {
	return s.userRepo.GetByID(userID)
}


