package repositories

import (
	"context"
	"ms1/internal/domain/aggregates"
)

type DocumentRepository interface {
	Save(ctx context.Context, document *aggregates.Document) error
	FindByID(ctx context.Context, id string) (*aggregates.Document, error)
	FindByUUID(ctx context.Context, uuid string) (*aggregates.Document, error)
	FindAll(ctx context.Context) ([]*aggregates.Document, error)
	Update(ctx context.Context, document *aggregates.Document) error
	Delete(ctx context.Context, id string) error
}
