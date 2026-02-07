package valueobjects

import (
	"errors"
	"regexp"
)

type RUC struct {
	value string
}

func NewRUC(value string) (*RUC, error) {
	pattern := `^\d{11}$`
	matched, err := regexp.MatchString(pattern, value)
	if err != nil || !matched {
		return nil, errors.New("RUC must be 11 digits")
	}
	
	return &RUC{value: value}, nil
}

func (r *RUC) Value() string {
	return r.value
}

func (r *RUC) Equals(other *RUC) bool {
	if other == nil {
		return false
	}
	return r.value == other.value
}
