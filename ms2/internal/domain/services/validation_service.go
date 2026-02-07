package services

import (
	"errors"
	"math"
	"ms2/internal/domain/valueobjects"
)

type ValidationService struct {
	igvRate float64
}

func NewValidationService() *ValidationService {
	return &ValidationService{
		igvRate: 0.18,
	}
}

func (s *ValidationService) ValidateDocument(doc *valueobjects.DocumentData) error {
	var calculatedTotalWithoutTaxes float64
	var calculatedTotalIGV float64
	
	for _, item := range doc.Items {
		expectedTotalPrice := item.UnitPrice * float64(item.Quantity)
		if !s.compareFloats(item.TotalPrice, expectedTotalPrice) {
			return errors.New("item total price mismatch")
		}
		
		expectedIGV := expectedTotalPrice * s.igvRate
		if !s.compareFloats(item.IGVTotal, expectedIGV) {
			return errors.New("item IGV mismatch")
		}
		
		calculatedTotalWithoutTaxes += item.TotalPrice
		calculatedTotalIGV += item.IGVTotal
	}
	
	if !s.compareFloats(doc.TotalWithoutTaxes, calculatedTotalWithoutTaxes) {
		return errors.New("total without taxes mismatch")
	}
	
	if !s.compareFloats(doc.TotalIGV, calculatedTotalIGV) {
		return errors.New("total IGV mismatch")
	}
	
	expectedTotal := calculatedTotalWithoutTaxes + calculatedTotalIGV
	if !s.compareFloats(doc.Total, expectedTotal) {
		return errors.New("total amount mismatch")
	}
	
	return nil
}

func (s *ValidationService) compareFloats(a, b float64) bool {
	return math.Abs(a-b) < 0.01
}
