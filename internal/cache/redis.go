package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr string) *RedisCache {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	return &RedisCache{client: client}
}

func (c *RedisCache) Close() {
	c.client.Close()
}

// Метод для записи статуса
func (c *RedisCache) SetStatus(ctx context.Context, id string, status string) error {
	// Статус в кэше будет жить 1 час
	return c.client.Set(ctx, "status:"+id, status, 1*time.Hour).Err()
}

// Метод для получения статуса
func (c *RedisCache) GetStatus(ctx context.Context, id string) (string, error) {
	return c.client.Get(ctx, "status:"+id).Result()
}
