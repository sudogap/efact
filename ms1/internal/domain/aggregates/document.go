package aggregates

import (
	"ms1/internal/domain/entities"
	"ms1/internal/domain/valueobjects"
	"time"

	"github.com/google/uuid"
)

type Document struct {
	id                  *valueobjects.DocumentID
	uuid                string
	issuerRUC           *valueobjects.RUC
	receiverRUC         *valueobjects.RUC
	issuedAt            time.Time
	totalWithoutTaxes   *valueobjects.Money
	totalIGV            *valueobjects.Money
	total               *valueobjects.Money
	items               []*entities.Item
	validation          *entities.Validation
}

func NewDocument(
	issuerRUC *valueobjects.RUC,
	receiverRUC *valueobjects.RUC,
	items []*entities.Item,
) (*Document, error) {
	docID, err := valueobjects.NewDocumentID()
	if err != nil {
		return nil, err
	}
	
	totalWithoutTaxes, _ := valueobjects.NewMoney(0)
	totalIGV, _ := valueobjects.NewMoney(0)
	
	for _, item := range items {
		totalWithoutTaxes = totalWithoutTaxes.Add(item.TotalPrice())
		totalIGV = totalIGV.Add(item.IGVTotal())
	}
	
	total := totalWithoutTaxes.Add(totalIGV)
	
	return &Document{
		id:                docID,
		uuid:              uuid.New().String(),
		issuerRUC:         issuerRUC,
		receiverRUC:       receiverRUC,
		issuedAt:          time.Now(),
		totalWithoutTaxes: totalWithoutTaxes,
		totalIGV:          totalIGV,
		total:             total,
		items:             items,
		validation:        entities.NewValidation(),
	}, nil
}

func (d *Document) ID() *valueobjects.DocumentID {
	return d.id
}

func (d *Document) UUID() string {
	return d.uuid
}

func (d *Document) IssuerRUC() *valueobjects.RUC {
	return d.issuerRUC
}

func (d *Document) ReceiverRUC() *valueobjects.RUC {
	return d.receiverRUC
}

func (d *Document) IssuedAt() time.Time {
	return d.issuedAt
}

func (d *Document) TotalWithoutTaxes() *valueobjects.Money {
	return d.totalWithoutTaxes
}

func (d *Document) TotalIGV() *valueobjects.Money {
	return d.totalIGV
}

func (d *Document) Total() *valueobjects.Money {
	return d.total
}

func (d *Document) Items() []*entities.Item {
	return d.items
}

func (d *Document) Validation() *entities.Validation {
	return d.validation
}

func (d *Document) UpdateValidation(validation *entities.Validation) {
	d.validation = validation
}
