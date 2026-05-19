package domain

import (
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	ID          uuid.UUID `json:"id"`
	Channel     string    `json:"channel"`
	Destination string    `json:"destination"`
	Content     string    `json:"content"`
	Status      string    `json:"status"`
	RetryCount  int       `json:"retry_count"`
	ScheduledAt time.Time `json:"sсheduled_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
