package usecases

import (
	"context"
	"ms1/internal/domain/aggregates"
	"ms1/internal/domain/repositories"
)

type GetDocumentUseCase struct {
	repository repositories.DocumentRepository
}

func NewGetDocumentUseCase(repository repositories.DocumentRepository) *GetDocumentUseCase {
	return &GetDocumentUseCase{repository: repository}
}

func (uc *GetDocumentUseCase) Execute(ctx context.Context, id string) (*aggregates.Document, error) {
	return uc.repository.FindByID(ctx, id)
}
