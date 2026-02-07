package valueobjects

import (
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"time"
)

type DocumentID struct {
	value string
}

func NewDocumentID() (*DocumentID, error) {
	rand.Seed(time.Now().UnixNano())
	
	letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	prefix := string(letters[rand.Intn(len(letters))]) +
		string(letters[rand.Intn(len(letters))]) +
		string(letters[rand.Intn(len(letters))]) +
		string(letters[rand.Intn(len(letters))])
	
	number := rand.Intn(1000000000)
	
	value := fmt.Sprintf("%s-%09d", prefix, number)
	
	return &DocumentID{value: value}, nil
}

func NewDocumentIDFromString(value string) (*DocumentID, error) {
	pattern := `^[A-Z]{4}-\d{9}$`
	matched, err := regexp.MatchString(pattern, value)
	if err != nil || !matched {
		return nil, errors.New("invalid document ID format")
	}
	
	return &DocumentID{value: value}, nil
}

func (d *DocumentID) Value() string {
	return d.value
}

func (d *DocumentID) Equals(other *DocumentID) bool {
	if other == nil {
		return false
	}
	return d.value == other.value
}
