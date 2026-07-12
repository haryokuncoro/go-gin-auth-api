package service

import (
	"context"
	"log/slog"
)

type EmailService interface {
	SendWelcomeEmail(ctx context.Context, email string)
}

type emailService struct {
	logger *slog.Logger
}

func NewEmailService(logger *slog.Logger) EmailService {
	return &emailService{logger: logger}
}

func (s *emailService) SendWelcomeEmail(ctx context.Context, email string) {
	s.logger.Info("sending welcome email", "email", email)
}
