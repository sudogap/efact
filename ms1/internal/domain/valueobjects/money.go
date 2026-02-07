package valueobjects

import (
	"errors"
	"math"
)

type Money struct {
	amount float64
}

func NewMoney(amount float64) (*Money, error) {
	if amount < 0 {
		return nil, errors.New("amount cannot be negative")
	}
	
	rounded := math.Round(amount*100) / 100
	
	return &Money{amount: rounded}, nil
}

func (m *Money) Amount() float64 {
	return m.amount
}

func (m *Money) Add(other *Money) *Money {
	result, _ := NewMoney(m.amount + other.amount)
	return result
}

func (m *Money) Multiply(factor float64) *Money {
	result, _ := NewMoney(m.amount * factor)
	return result
}

func (m *Money) Equals(other *Money) bool {
	if other == nil {
		return false
	}
	return math.Abs(m.amount-other.amount) < 0.01
}
