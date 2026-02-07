package usecases

import (
	"context"
	"ms1/internal/domain/repositories"
)

type DeleteDocumentUseCase struct {
	repository repositories.DocumentRepository
}

func NewDeleteDocumentUseCase(repository repositories.DocumentRepository) *DeleteDocumentUseCase {
	return &DeleteDocumentUseCase{repository: repository}
}

func (uc *DeleteDocumentUseCase) Execute(ctx context.Context, id string) error {
	return uc.repository.Delete(ctx, id)
}
