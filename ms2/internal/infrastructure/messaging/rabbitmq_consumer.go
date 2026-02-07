package messaging

import (
	"context"
	"encoding/json"
	"log"
	"ms2/internal/application/usecases"
	"ms2/internal/domain/valueobjects"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQConsumer struct {
	channel *amqp.Channel
	useCase *usecases.ProcessDocumentUseCase
}

func NewRabbitMQConsumer(
	conn *amqp.Connection,
	useCase *usecases.ProcessDocumentUseCase,
) (*RabbitMQConsumer, error) {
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
	
	return &RabbitMQConsumer{
		channel: channel,
		useCase: useCase,
	}, nil
}

func (c *RabbitMQConsumer) Start(ctx context.Context) error {
	msgs, err := c.channel.Consume(
		"document.created",
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}
	
	log.Println("Consumer started, waiting for messages...")
	
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg := <-msgs:
			c.handleMessage(ctx, msg)
		}
	}
}

func (c *RabbitMQConsumer) handleMessage(ctx context.Context, msg amqp.Delivery) {
	var doc valueobjects.DocumentData
	if err := json.Unmarshal(msg.Body, &doc); err != nil {
		log.Printf("Failed to unmarshal message: %v", err)
		msg.Nack(false, false)
		return
	}
	
	log.Printf("Processing document: %s", doc.UUID)
	
	if err := c.useCase.Execute(ctx, &doc); err != nil {
		log.Printf("Failed to process document: %v", err)
		msg.Nack(false, false)
		return
	}
	
	log.Printf("Document processed successfully: %s", doc.UUID)
	msg.Ack(false)
}

func (c *RabbitMQConsumer) Close() error {
	return c.channel.Close()
}
