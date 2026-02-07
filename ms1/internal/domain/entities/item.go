package entities

import (
	"ms1/internal/domain/valueobjects"
)

type Item struct {
	description string
	unitPrice   *valueobjects.Money
	quantity    *valueobjects.Quantity
	totalPrice  *valueobjects.Money
	igvTotal    *valueobjects.Money
}

func NewItem(
	description string,
	unitPrice *valueobjects.Money,
	quantity *valueobjects.Quantity,
) (*Item, error) {
	totalPrice := unitPrice.Multiply(float64(quantity.Value()))
	igvTotal := totalPrice.Multiply(0.18)
	
	return &Item{
		description: description,
		unitPrice:   unitPrice,
		quantity:    quantity,
		totalPrice:  totalPrice,
		igvTotal:    igvTotal,
	}, nil
}

func (i *Item) Description() string {
	return i.description
}

func (i *Item) UnitPrice() *valueobjects.Money {
	return i.unitPrice
}

func (i *Item) Quantity() *valueobjects.Quantity {
	return i.quantity
}

func (i *Item) TotalPrice() *valueobjects.Money {
	return i.totalPrice
}

func (i *Item) IGVTotal() *valueobjects.Money {
	return i.igvTotal
}
