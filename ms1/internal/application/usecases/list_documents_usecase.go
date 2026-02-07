package usecases

import (
	"context"
	"ms1/internal/domain/aggregates"
	"ms1/internal/domain/repositories"
)

type ListDocumentsUseCase struct {
	repository repositories.DocumentRepository
}

func NewListDocumentsUseCase(repository repositories.DocumentRepository) *ListDocumentsUseCase {
	return &ListDocumentsUseCase{repository: repository}
}

func (uc *ListDocumentsUseCase) Execute(ctx context.Context) ([]*aggregates.Document, error) {
	return uc.repository.FindAll(ctx)
}
