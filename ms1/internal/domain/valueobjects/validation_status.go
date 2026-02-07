package valueobjects

import "errors"

type ValidationStatus string

const (
	StatusValid   ValidationStatus = "Válido"
	StatusInvalid ValidationStatus = "Inválido"
	StatusPending ValidationStatus = "Pendiente"
)

func NewValidationStatus(status string) (*ValidationStatus, error) {
	vs := ValidationStatus(status)
	
	switch vs {
	case StatusValid, StatusInvalid, StatusPending:
		return &vs, nil
	default:
		return nil, errors.New("invalid validation status")
	}
}

func (v *ValidationStatus) String() string {
	return string(*v)
}

func (v *ValidationStatus) IsValid() bool {
	return *v == StatusValid
}

func (v *ValidationStatus) IsInvalid() bool {
	return *v == StatusInvalid
}

func (v *ValidationStatus) IsPending() bool {
	return *v == StatusPending
}
