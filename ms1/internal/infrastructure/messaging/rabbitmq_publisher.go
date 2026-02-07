package messaging

import (
	"context"
	"encoding/json"
	"ms1/internal/domain/events"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQPublisher struct {
	channel *amqp.Channel
}

func NewRabbitMQPublisher(conn *amqp.Connection) (*RabbitMQPublisher, error) {
	channel, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	
	_, err = channel.QueueDeclare(
		"document.created",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}
	
	return &RabbitMQPublisher{channel: channel}, nil
}

func (p *RabbitMQPublisher) PublishDocumentCreated(ctx context.Context, event *events.DocumentCreatedEvent) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	
	return p.channel.PublishWithContext(
		ctx,
		"",
		"document.created",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

func (p *RabbitMQPublisher) Close() error {
	return p.channel.Close()
}
