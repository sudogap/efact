package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
)

type SignatureService struct {
	privateKey []byte
}

func NewSignatureService(privateKey string) *SignatureService {
	key := sha256.Sum256([]byte(privateKey))
	return &SignatureService{
		privateKey: key[:],
	}
}

func (s *SignatureService) SignDocument(document interface{}) (string, error) {
	docBytes, err := json.Marshal(document)
	if err != nil {
		return "", err
	}
	
	hash := sha256.Sum256(docBytes)
	hashStr := hex.EncodeToString(hash[:])
	
	encrypted, err := s.encrypt([]byte(hashStr))
	if err != nil {
		return "", err
	}
	
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

func (s *SignatureService) encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.privateKey)
	if err != nil {
		return nil, err
	}
	
	ciphertext := make([]byte, aes.BlockSize+len(plaintext))
	iv := ciphertext[:aes.BlockSize]
	
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}
	
	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(ciphertext[aes.BlockSize:], plaintext)
	
	return ciphertext, nil
}
