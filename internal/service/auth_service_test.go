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

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}

func TestRegister_Success(t *testing.T) {
	repo := new(mockUserRepo)
	repo.On("CreateUser", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)

	svc := service.NewAuthService(repo, "secret", time.Hour, newTestLogger())

	resp, err := svc.Register(context.Background(), models.RegisterRequest{
		Email:    "test@example.com",
		Password: "password123",
	})

	require.NoError(t, err)
	assert.Equal(t, "test@example.com", resp.Email)
	repo.AssertExpectations(t)
}

func TestRegister_EmailTaken(t *testing.T) {
	repo := new(mockUserRepo)
	repo.On("CreateUser", mock.Anything, mock.Anything).Return(repository.ErrEmailAlreadyExists)

	svc := service.NewAuthService(repo, "secret", time.Hour, newTestLogger())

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

	svc := service.NewAuthService(repo, "secret", time.Hour, newTestLogger())

	token, err := svc.Login(context.Background(), models.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	})

	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestLogin_InvalidPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	repo := new(mockUserRepo)
	repo.On("GetUserByEmail", mock.Anything, "test@example.com").Return(&models.User{
		ID:           "u1",
		Email:        "test@example.com",
		PasswordHash: string(hash),
	}, nil)

	svc := service.NewAuthService(repo, "secret", time.Hour, newTestLogger())

	_, err := svc.Login(context.Background(), models.LoginRequest{
		Email:    "test@example.com",
		Password: "wrongpass",
	})

	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
}

func TestLogin_UserNotFound(t *testing.T) {
	repo := new(mockUserRepo)
	repo.On("GetUserByEmail", mock.Anything, "missing@example.com").Return(nil, repository.ErrUserNotFound)

	svc := service.NewAuthService(repo, "secret", time.Hour, newTestLogger())

	_, err := svc.Login(context.Background(), models.LoginRequest{
		Email:    "missing@example.com",
		Password: "whatever",
	})

	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
}