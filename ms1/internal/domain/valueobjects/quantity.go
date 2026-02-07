package valueobjects

import "errors"

type Quantity struct {
	value int
}

func NewQuantity(value int) (*Quantity, error) {
	if value <= 0 {
		return nil, errors.New("quantity must be positive")
	}
	
	return &Quantity{value: value}, nil
}

func (q *Quantity) Value() int {
	return q.value
}

func (q *Quantity) Equals(other *Quantity) bool {
	if other == nil {
		return false
	}
	return q.value == other.value
}
