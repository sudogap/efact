package usecases

import (
	"context"
	"ms1/internal/application/ports"
	"ms1/internal/domain/aggregates"
	"ms1/internal/domain/entities"
	"ms1/internal/domain/events"
	"ms1/internal/domain/repositories"
	"ms1/internal/domain/valueobjects"
)

type CreateDocumentUseCase struct {
	repository repositories.DocumentRepository
	publisher  ports.EventPublisher
}

func NewCreateDocumentUseCase(
	repository repositories.DocumentRepository,
	publisher ports.EventPublisher,
) *CreateDocumentUseCase {
	return &CreateDocumentUseCase{
		repository: repository,
		publisher:  publisher,
	}
}

type CreateDocumentInput struct {
	IssuerRUC   string
	ReceiverRUC string
	Items       []CreateItemInput
}

type CreateItemInput struct {
	Description string
	UnitPrice   float64
	Quantity    int
}

func (uc *CreateDocumentUseCase) Execute(ctx context.Context, input CreateDocumentInput) (*aggregates.Document, error) {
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
	
	document, err := aggregates.NewDocument(issuerRUC, receiverRUC, items)
	if err != nil {
		return nil, err
	}
	
	if err := uc.repository.Save(ctx, document); err != nil {
		return nil, err
	}
	
	event := uc.buildEvent(document)
	if err := uc.publisher.PublishDocumentCreated(ctx, event); err != nil {
		return nil, err
	}
	
	return document, nil
}

func (uc *CreateDocumentUseCase) buildEvent(doc *aggregates.Document) *events.DocumentCreatedEvent {
	items := make([]events.Item, 0, len(doc.Items()))
	for _, item := range doc.Items() {
		items = append(items, events.Item{
			Description: item.Description(),
			UnitPrice:   item.UnitPrice().Amount(),
			Quantity:    item.Quantity().Value(),
			TotalPrice:  item.TotalPrice().Amount(),
			IGVTotal:    item.IGVTotal().Amount(),
		})
	}
	
	return &events.DocumentCreatedEvent{
		DocumentID:        doc.ID().Value(),
		UUID:              doc.UUID(),
		IssuerRUC:         doc.IssuerRUC().Value(),
		ReceiverRUC:       doc.ReceiverRUC().Value(),
		IssuedAt:          doc.IssuedAt(),
		TotalWithoutTaxes: doc.TotalWithoutTaxes().Amount(),
		TotalIGV:          doc.TotalIGV().Amount(),
		Total:             doc.Total().Amount(),
		Items:             items,
	}
}
