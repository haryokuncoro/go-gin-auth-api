package service_test

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/haryokuncoro/go-gin-auth-api/internal/models"
	"github.com/haryokuncoro/go-gin-auth-api/internal/repository"
	"github.com/haryokuncoro/go-gin-auth-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepo struct {
	mock.Mock
}

func (m *mockUserRepo) CreateUser(ctx context.Context, u *models.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func (m *mockUserRepo) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

type mockLoginHistoryRepo struct {
	mock.Mock
}

func (m *mockLoginHistoryRepo) CreateLoginHistory(ctx context.Context, h *models.LoginHistory) error {
	args := m.Called(ctx, h)
	return args.Error(0)
}

type mockEmailService struct {
	mock.Mock
}

func (m *mockEmailService) SendWelcomeEmail(ctx context.Context, email string) {
	m.Called(ctx, email)
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}

func TestRegister_Success(t *testing.T) {
	repo := new(mockUserRepo)
	repo.On("CreateUser", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)

	done := make(chan struct{}, 1)
	emailSvc := new(mockEmailService)
	emailSvc.On("SendWelcomeEmail", mock.Anything, "test@example.com").Run(func(args mock.Arguments) {
		done <- struct{}{}
	}).Return()

	svc := service.NewAuthService(repo, new(mockLoginHistoryRepo), "secret", time.Hour, newTestLogger(), emailSvc)

	resp, err := svc.Register(context.Background(), models.RegisterRequest{
		Email:    "test@example.com",
		Password: "password123",
	})

	require.NoError(t, err)
	assert.Equal(t, "test@example.com", resp.Email)

	select {
	case <-done:
		// email sent
	case <-time.After(1 * time.Second):
		t.Fatal("welcome email was not sent")
	}

	repo.AssertExpectations(t)
	emailSvc.AssertExpectations(t)
}

func TestRegister_EmailTaken(t *testing.T) {
	repo := new(mockUserRepo)
	repo.On("CreateUser", mock.Anything, mock.Anything).Return(repository.ErrEmailAlreadyExists)

	emailSvc := new(mockEmailService)
	svc := service.NewAuthService(repo, new(mockLoginHistoryRepo), "secret", time.Hour, newTestLogger(), emailSvc)

	_, err := svc.Register(context.Background(), models.RegisterRequest{
		Email:    "taken@example.com",
		Password: "password123",
	})

	assert.ErrorIs(t, err, service.ErrEmailTaken)
}

func TestLogin_Success(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	repo := new(mockUserRepo)
	repo.On("GetUserByEmail", mock.Anything, "test@example.com").Return(&models.User{
		ID:           "u1",
		Email:        "test@example.com",
		PasswordHash: string(hash),
	}, nil)

	done := make(chan struct{}, 1)
	historyRepo := new(mockLoginHistoryRepo)
	historyRepo.On("CreateLoginHistory", mock.Anything, mock.AnythingOfType("*models.LoginHistory")).Run(func(args mock.Arguments) {
		done <- struct{}{}
	}).Return(nil)

	emailSvc := new(mockEmailService)
	svc := service.NewAuthService(repo, historyRepo, "secret", time.Hour, newTestLogger(), emailSvc)

	token, err := svc.Login(context.Background(), models.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}, models.LoginMeta{IPAddress: "127.0.0.1", UserAgent: "test-agent"})

	require.NoError(t, err)
	assert.NotEmpty(t, token)

	select {
	case <-done:
		// login history recorded
	case <-time.After(1 * time.Second):
		t.Fatal("login history was not recorded")
	}

	historyRepo.AssertExpectations(t)
}

func TestLogin_InvalidPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	repo := new(mockUserRepo)
	repo.On("GetUserByEmail", mock.Anything, "test@example.com").Return(&models.User{
		ID:           "u1",
		Email:        "test@example.com",
		PasswordHash: string(hash),
	}, nil)

	emailSvc := new(mockEmailService)
	svc := service.NewAuthService(repo, new(mockLoginHistoryRepo), "secret", time.Hour, newTestLogger(), emailSvc)

	_, err := svc.Login(context.Background(), models.LoginRequest{
		Email:    "test@example.com",
		Password: "wrongpass",
	}, models.LoginMeta{})

	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
  }

func TestLogin_UserNotFound(t *testing.T) {
	repo := new(mockUserRepo)
	repo.On("GetUserByEmail", mock.Anything, "missing@example.com").Return(nil, repository.ErrUserNotFound)

	emailSvc := new(mockEmailService)
	svc := service.NewAuthService(repo, new(mockLoginHistoryRepo), "secret", time.Hour, newTestLogger(), emailSvc)

	_, err := svc.Login(context.Background(), models.LoginRequest{
		Email:    "missing@example.com",
		Password: "whatever",
	}, models.LoginMeta{})

	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
}
