package service

import (
	"context"
	"delayednotifier/internal/broker"
	"delayednotifier/internal/cache"
	"delayednotifier/internal/domain"
	"delayednotifier/internal/repository"

	"github.com/google/uuid"
)

type NotificationService struct {
	repos  repository.Repository
	cache  *cache.RedisCache
	broker *broker.RabbitBroker
}

func NewNotificationService(r repository.Repository, c *cache.RedisCache, b *broker.RabbitBroker) *NotificationService {
	return &NotificationService{repos: r, cache: c, broker: b}
}

// Создание нового уведомления
func (n NotificationService) CreateNotification(ctx context.Context, ntf domain.Notification) (uuid.UUID, error) {

	ntf.ID = uuid.New()

	if err := n.repos.Create(ctx, ntf); err != nil {
		return uuid.Nil, err
	}

	msg := []byte(`{"id": "}` + ntf.ID.String() + `"}`)
	if err := n.broker.Publish(ctx, "notifications", msg); err != nil {
		return uuid.Nil, err
	}

	return ntf.ID, nil
}
