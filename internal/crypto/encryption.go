package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

const (
	// PBKDF2 parameters
	PBKDF2Iterations = 100000
	KeyLength        = 32 // AES-256
	SaltLength       = 32
	NonceLength      = 12 // GCM standard nonce size
)

var (
	ErrInvalidPassword = errors.New("invalid password")
	ErrDecryptionFailed = errors.New("decryption failed")
)

// Service handles encryption and decryption operations
type Service struct {
	masterKey []byte
}

// NewService creates a new crypto service with derived key from master password
func NewService(masterPassword string, salt []byte) *Service {
	key := pbkdf2.Key([]byte(masterPassword), salt, PBKDF2Iterations, KeyLength, sha256.New)
	return &Service{
		masterKey: key,
	}
}

// GenerateSalt generates a random salt
func GenerateSalt() ([]byte, error) {
	salt := make([]byte, SaltLength)
	_, err := rand.Read(salt)
	if err != nil {
		return nil, err
	}
	return salt, nil
}

// HashPassword creates a hash of the master password for verification
func HashPassword(password string, salt []byte) []byte {
	return pbkdf2.Key([]byte(password), salt, PBKDF2Iterations, KeyLength, sha256.New)
}

// VerifyPassword verifies if the provided password matches the stored hash
func VerifyPassword(password string, salt, hash []byte) bool {
	derivedHash := HashPassword(password, salt)
	if len(derivedHash) != len(hash) {
		return false
	}

	// Constant time comparison
	result := byte(0)
	for i := 0; i < len(hash); i++ {
		result |= derivedHash[i] ^ hash[i]
	}
	return result == 0
}

// Encrypt encrypts plaintext using AES-GCM
func (s *Service) Encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.masterKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Encrypt and append nonce at the beginning
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// Decrypt decrypts ciphertext using AES-GCM
func (s *Service) Decrypt(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.masterKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, ErrDecryptionFailed
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrDecryptionFailed
	}

	return plaintext, nil
}

// EncryptString encrypts a string
func (s *Service) EncryptString(plaintext string) ([]byte, error) {
	return s.Encrypt([]byte(plaintext))
}

// DecryptString decrypts to a string
func (s *Service) DecryptString(ciphertext []byte) (string, error) {
	plaintext, err := s.Decrypt(ciphertext)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// EncryptJSON encrypts any JSON-serializable object
func (s *Service) EncryptJSON(data interface{}) ([]byte, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return s.Encrypt(jsonData)
}

// DecryptJSON decrypts and unmarshals JSON data
func (s *Service) DecryptJSON(ciphertext []byte, v interface{}) error {
	plaintext, err := s.Decrypt(ciphertext)
	if err != nil {
		return err
	}
	return json.Unmarshal(plaintext, v)
}

// EncryptPassword encrypts a credential password
func (s *Service) EncryptPassword(password string) ([]byte, error) {
	return s.EncryptString(password)
}

// DecryptPassword decrypts a credential password
func (s *Service) DecryptPassword(encryptedPassword []byte) (string, error) {
	return s.DecryptString(encryptedPassword)
}
