// @title           Go Auth API
// @version         1.0
// @description     Register/Login API built with Gin, pgx, JWT and Swagger.
// @host            localhost:8080
// @BasePath        /api/v1
package main

import (
	"context"
	"log/slog"
	"os"

	_ "github.com/haryokuncoro/go-gin-auth-api/docs"
	"github.com/haryokuncoro/go-gin-auth-api/internal/config"
	"github.com/haryokuncoro/go-gin-auth-api/internal/db"
	"github.com/haryokuncoro/go-gin-auth-api/internal/handler"
	"github.com/haryokuncoro/go-gin-auth-api/internal/repository"
	"github.com/haryokuncoro/go-gin-auth-api/internal/router"
	"github.com/haryokuncoro/go-gin-auth-api/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DBDsn)
	if err != nil {
		logger.Error("failed to connect to db", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	userRepo := repository.NewPostgresUserRepository(pool)
	loginHistoryRepo := repository.NewPostgresLoginHistoryRepository(pool)
	emailSvc := service.NewEmailService(logger)
	authSvc := service.NewAuthService(userRepo, loginHistoryRepo, cfg.JWTSecret, cfg.JWTExpiry, logger, emailSvc)
	authHandler := handler.NewAuthHandler(authSvc)

	r := router.New(authHandler, logger)

	logger.Info("starting server", "port", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
