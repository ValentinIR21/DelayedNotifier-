package repository

import (
	"context"
	"delayednotifier/internal/domain"

	"github.com/google/uuid"
)

type NotificationRepository interface {
	Create(ctx context.Context, ntf domain.Notification) error
	FindByID(ctx context.Context, id uuid.UUID) (string, error)
	CancelByID(ctx context.Context, id uuid.UUID) error
}

type Repository interface {
	NotificationRepository
	Close()
}
