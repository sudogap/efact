package usecases

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"ms1/internal/domain/repositories"
)

type VerifyDocumentUseCase struct {
	repository repositories.DocumentRepository
}

func NewVerifyDocumentUseCase(repository repositories.DocumentRepository) *VerifyDocumentUseCase {
	return &VerifyDocumentUseCase{repository: repository}
}

type VerifyDocumentInput struct {
	UUID      string                 `json:"uuid"`
	Signature string                 `json:"signature"`
	Document  map[string]interface{} `json:"document"`
}

func (uc *VerifyDocumentUseCase) Execute(ctx context.Context, input VerifyDocumentInput) (bool, error) {
	doc, err := uc.repository.FindByUUID(ctx, input.UUID)
	if err != nil {
		return false, err
	}
	
	if doc.Validation().Signature() != input.Signature {
		return false, errors.New("signature mismatch")
	}
	
	docBytes, err := json.Marshal(input.Document)
	if err != nil {
		return false, err
	}
	
	hash := sha256.Sum256(docBytes)
	hashStr := hex.EncodeToString(hash[:])
	
	_ = hashStr
	
	return doc.Validation().Status().IsValid(), nil
}
