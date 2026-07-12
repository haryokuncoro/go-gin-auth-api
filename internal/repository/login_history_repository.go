package repository

import (
	"context"

	"github.com/haryokuncoro/go-gin-auth-api/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LoginHistoryRepository interface {
	CreateLoginHistory(ctx context.Context, h *models.LoginHistory) error
}

type PostgresLoginHistoryRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresLoginHistoryRepository(pool *pgxpool.Pool) *PostgresLoginHistoryRepository {
	return &PostgresLoginHistoryRepository{pool: pool}
}

func (r *PostgresLoginHistoryRepository) CreateLoginHistory(ctx context.Context, h *models.LoginHistory) error {
	query := `INSERT INTO login_history (id, user_id, ip_address, user_agent, created_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.pool.Exec(ctx, query, h.ID, h.UserID, h.IPAddress, h.UserAgent, h.CreatedAt)
	return err
}
