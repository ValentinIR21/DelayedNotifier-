package broker

import (
	"context"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitBroker struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitBroker(url string) (*RabbitBroker, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения к RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("Ошибка открытия канала: %w", err)
	}

	return &RabbitBroker{conn: conn, channel: ch}, nil
}

// Добавляем задачу в очередь
func (b *RabbitBroker) Publish(ctx context.Context, queueName string, body []byte) error {

	_, err := b.channel.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		return err
	}

	return b.channel.PublishWithContext(ctx, "", queueName, false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}
