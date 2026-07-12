package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/haryokuncoro/go-gin-auth-api/internal/handler"
	"github.com/haryokuncoro/go-gin-auth-api/internal/models"
	"github.com/haryokuncoro/go-gin-auth-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockAuthService struct {
	mock.Mock
}

func (m *mockAuthService) Register(ctx context.Context, req models.RegisterRequest) (*models.UserResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.UserResponse), args.Error(1)
}

func (m *mockAuthService) Login(ctx context.Context, req models.LoginRequest, meta models.LoginMeta) (string, error) {
	args := m.Called(ctx, req, meta)
	return args.String(0), args.Error(1)
}

func setupRouter(svc service.AuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewAuthHandler(svc)
	r := gin.New()
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
	return r
}

func TestRegisterHandler_Success(t *testing.T) {
	svc := new(mockAuthService)
	svc.On("Register", mock.Anything, mock.Anything).Return(&models.UserResponse{ID: "1", Email: "a@b.com"}, nil)

	r := setupRouter(svc)
	body, _ := json.Marshal(models.RegisterRequest{Email: "a@b.com", Password: "password123"})

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestRegisterHandler_ValidationError(t *testing.T) {
	svc := new(mockAuthService)
	r := setupRouter(svc)

	body, _ := json.Marshal(map[string]string{"email": "not-an-email", "password": "123"})
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLoginHandler_Success(t *testing.T) {
	svc := new(mockAuthService)
	svc.On("Login", mock.Anything, mock.Anything, mock.Anything).Return("fake.jwt.token", nil)

	r := setupRouter(svc)
	body, _ := json.Marshal(models.LoginRequest{Email: "a@b.com", Password: "password123"})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestLoginHandler_InvalidCredentials(t *testing.T) {
	svc := new(mockAuthService)
	svc.On("Login", mock.Anything, mock.Anything, mock.Anything).Return("", service.ErrInvalidCredentials)

	r := setupRouter(svc)
	body, _ := json.Marshal(models.LoginRequest{Email: "a@b.com", Password: "wrong"})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}