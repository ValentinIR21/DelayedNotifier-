package repository

import (
	"context"
	"delayednotifier/internal/domain"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(ctx context.Context, connstring string) (*PostgresRepository, error) {

	pool, err := pgxpool.New(ctx, connstring)
	if err != nil {
		return nil, fmt.Errorf("(repository) Не удалось создать pool соединений: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("(repository) БД не отвечает на запросы: %w", err)
	}

	return &PostgresRepository{pool: pool}, nil
}

func (r *PostgresRepository) Close() {
	r.pool.Close()
}

// Создания уведомления
func (r *PostgresRepository) Create(ctx context.Context, ntf domain.Notification) error {

	const query = `
		INSERT INTO notifications (
			id, channel, destination, content, status, 
			scheduled_at, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.pool.Exec(ctx, query,
		ntf.ID,
		ntf.Channel,
		ntf.Destination,
		ntf.Content,
		ntf.Status,
		ntf.ScheduledAt,
		ntf.CreatedAt,
		ntf.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("(reposiroty) Ошибка создания уведомления: %w", err)
	}

	slog.Info("уведомление сохранено в БД",
		"id", ntf.ID,
		"channel", ntf.Channel,
		"destination", ntf.Destination,
	)
	return nil
}

// Запрос статуса уведомления
func (r *PostgresRepository) FindByID(ctx context.Context, id uuid.UUID) (string, error) {

	const query = `SELECT status FROM notifications WHERE id = $1`
	var status string

	err := r.pool.QueryRow(ctx, query, id).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("уведомление с id %s не найдено", id)
		}
		return "", fmt.Errorf("(repository) ошибка при поиске статуса: %w", err)
	}

	return status, nil
}

// Отмена уведомления
func (r *PostgresRepository) CancelByID(ctx context.Context, id uuid.UUID) error {
	const query = `
        UPDATE notifications 
        SET status = 'canceled', updated_at = NOW() 
        WHERE id = $1 AND status = 'scheduled'
    `

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("(repository) Ошибка отмены: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("уведомление не найдено или его уже нельзя отменить")
	}

	return nil
}
