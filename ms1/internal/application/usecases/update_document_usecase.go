package usecases

import (
	"context"
	"ms1/internal/domain/aggregates"
	"ms1/internal/domain/entities"
	"ms1/internal/domain/repositories"
	"ms1/internal/domain/valueobjects"
)

type UpdateDocumentUseCase struct {
	repository repositories.DocumentRepository
}

func NewUpdateDocumentUseCase(repository repositories.DocumentRepository) *UpdateDocumentUseCase {
	return &UpdateDocumentUseCase{repository: repository}
}

type UpdateDocumentInput struct {
	ID          string
	IssuerRUC   string
	ReceiverRUC string
	Items       []CreateItemInput
}

func (uc *UpdateDocumentUseCase) Execute(ctx context.Context, input UpdateDocumentInput) (*aggregates.Document, error) {
	existingDoc, err := uc.repository.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	
	issuerRUC, err := valueobjects.NewRUC(input.IssuerRUC)
	if err != nil {
		return nil, err
	}
	
	receiverRUC, err := valueobjects.NewRUC(input.ReceiverRUC)
	if err != nil {
		return nil, err
	}
	
	items := make([]*entities.Item, 0, len(input.Items))
	for _, itemInput := range input.Items {
		unitPrice, err := valueobjects.NewMoney(itemInput.UnitPrice)
		if err != nil {
			return nil, err
		}
		
		quantity, err := valueobjects.NewQuantity(itemInput.Quantity)
		if err != nil {
			return nil, err
		}
		
		item, err := entities.NewItem(itemInput.Description, unitPrice, quantity)
		if err != nil {
			return nil, err
		}
		
		items = append(items, item)
	}
	
	updatedDoc, err := aggregates.NewDocument(issuerRUC, receiverRUC, items)
	if err != nil {
		return nil, err
	}
	
	updatedDoc.UpdateValidation(existingDoc.Validation())
	
	if err := uc.repository.Update(ctx, updatedDoc); err != nil {
		return nil, err
	}
	
	return updatedDoc, nil
}
