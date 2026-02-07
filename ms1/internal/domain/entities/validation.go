package entities

import (
	"ms1/internal/domain/valueobjects"
	"time"
)

type Validation struct {
	validatedAt time.Time
	signature   string
	status      *valueobjects.ValidationStatus
}

func NewValidation() *Validation {
	status := valueobjects.StatusPending
	return &Validation{
		status: &status,
	}
}

func (v *Validation) ValidatedAt() time.Time {
	return v.validatedAt
}

func (v *Validation) Signature() string {
	return v.signature
}

func (v *Validation) Status() *valueobjects.ValidationStatus {
	return v.status
}

func (v *Validation) MarkAsValid(signature string) {
	v.validatedAt = time.Now()
	v.signature = signature
	status := valueobjects.StatusValid
	v.status = &status
}

func (v *Validation) MarkAsInvalid() {
	v.validatedAt = time.Now()
	status := valueobjects.StatusInvalid
	v.status = &status
}
