package usecases

import (
	"context"
	"ms2/internal/domain/services"
	"ms2/internal/domain/valueobjects"
	"ms2/internal/infrastructure/persistence"
)

type ProcessDocumentUseCase struct {
	validationService *services.ValidationService
	signatureService  *services.SignatureService
	repository        *persistence.MongoDBRepository
}

func NewProcessDocumentUseCase(
	validationService *services.ValidationService,
	signatureService *services.SignatureService,
	repository *persistence.MongoDBRepository,
) *ProcessDocumentUseCase {
	return &ProcessDocumentUseCase{
		validationService: validationService,
		signatureService:  signatureService,
		repository:        repository,
	}
}

func (uc *ProcessDocumentUseCase) Execute(ctx context.Context, doc *valueobjects.DocumentData) error {
	err := uc.validationService.ValidateDocument(doc)
	
	if err != nil {
		return uc.repository.MarkAsInvalid(ctx, doc.UUID)
	}
	
	signature, err := uc.signatureService.SignDocument(doc)
	if err != nil {
		return uc.repository.MarkAsInvalid(ctx, doc.UUID)
	}
	
	return uc.repository.MarkAsValid(ctx, doc.UUID, signature)
}
