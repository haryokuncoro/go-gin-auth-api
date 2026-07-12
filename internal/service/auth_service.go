package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/haryokuncoro/go-gin-auth-api/internal/models"
	"github.com/haryokuncoro/go-gin-auth-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email already registered")
)

type AuthService interface {
	Register(ctx context.Context, req models.RegisterRequest) (*models.UserResponse, error)
	Login(ctx context.Context, req models.LoginRequest, meta models.LoginMeta) (string, error)
}

type authService struct {
	repo             repository.UserRepository
	loginHistoryRepo repository.LoginHistoryRepository
	jwtSecret        string
	jwtExpiry        time.Duration
	logger           *slog.Logger
	emailService     EmailService
}

func NewAuthService(repo repository.UserRepository, loginHistoryRepo repository.LoginHistoryRepository, jwtSecret string, jwtExpiry time.Duration, logger *slog.Logger, emailService EmailService) AuthService {
	return &authService{
		repo:             repo,
		loginHistoryRepo: loginHistoryRepo,
		jwtSecret:        jwtSecret,
		jwtExpiry:        jwtExpiry,
		logger:           logger,
		emailService:     emailService,
	}
}

func (s *authService) Register(ctx context.Context, req models.RegisterRequest) (*models.UserResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Error("failed to hash password", "error", err)
		return nil, err
	}

	user := &models.User{
		ID:           uuid.NewString(),
		Email:        req.Email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		if errors.Is(err, repository.ErrEmailAlreadyExists) {
			return nil, ErrEmailTaken
		}
		s.logger.Error("failed to create user", "error", err)
		return nil, err
	}

	go s.emailService.SendWelcomeEmail(context.Background(), user.Email)

	return &models.UserResponse{ID: user.ID, Email: user.Email}, nil
}

func (s *authService) Login(ctx context.Context, req models.LoginRequest, meta models.LoginMeta) (string, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		s.logger.Error("failed to fetch user", "error", err)
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		s.logger.Error("failed to generate token", "error", err)
		return "", err
	}

	go s.recordLoginHistory(context.Background(), user.ID, meta)

	return token, nil
}

func (s *authService) recordLoginHistory(ctx context.Context, userID string, meta models.LoginMeta) {
	history := &models.LoginHistory{
		ID:        uuid.NewString(),
		UserID:    userID,
		IPAddress: meta.IPAddress,
		UserAgent: meta.UserAgent,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.loginHistoryRepo.CreateLoginHistory(ctx, history); err != nil {
		s.logger.Error("failed to record login history", "error", err, "user_id", userID)
	}
}

func (s *authService) generateToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(s.jwtExpiry).Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}
