package ports

import (
	"context"
	"ms1/internal/domain/events"
)

type EventPublisher interface {
	PublishDocumentCreated(ctx context.Context, event *events.DocumentCreatedEvent) error
}
