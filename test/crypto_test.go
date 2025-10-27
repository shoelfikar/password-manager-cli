package test

import (
	"testing"

	"github.com/yourusername/password-manager/internal/crypto"
	"github.com/yourusername/password-manager/internal/models"
)

func TestEncryptDecryptVault(t *testing.T) {
	// Generate vault salt
	vaultSalt, err := crypto.GenerateSalt()
	if err != nil {
		t.Fatalf("Failed to generate salt: %v", err)
	}

	// Master password
	masterPassword := "test123"

	// Create crypto service
	cryptoService := crypto.NewService(masterPassword, vaultSalt)

	// Create test vault
	vault := models.NewVault(vaultSalt)

	// Add test credential
	cred := models.NewCredential("Gmail", "test@gmail.com", "myPassword123", "test hint", "https://gmail.com", "notes")
	vault.AddCredential(cred)

	// Encrypt vault
	encryptedData, err := cryptoService.EncryptJSON(vault)
	if err != nil {
		t.Fatalf("Failed to encrypt vault: %v", err)
	}

	t.Logf("Encrypted vault size: %d bytes", len(encryptedData))

	// Decrypt vault
	var decryptedVault models.Vault
	err = cryptoService.DecryptJSON(encryptedData, &decryptedVault)
	if err != nil {
		t.Fatalf("Failed to decrypt vault: %v", err)
	}

	// Verify
	if len(decryptedVault.Credentials) != 1 {
		t.Fatalf("Expected 1 credential, got %d", len(decryptedVault.Credentials))
	}

	if decryptedVault.Credentials[0].Name != "Gmail" {
		t.Errorf("Expected name 'Gmail', got '%s'", decryptedVault.Credentials[0].Name)
	}

	if decryptedVault.Credentials[0].Password != "myPassword123" {
		t.Errorf("Expected password 'myPassword123', got '%s'", decryptedVault.Credentials[0].Password)
	}

	t.Log("✓ Encrypt/Decrypt test passed!")
}

func TestPasswordVerification(t *testing.T) {
	password := "testPassword123"

	// Generate salt
	salt, err := crypto.GenerateSalt()
	if err != nil {
		t.Fatalf("Failed to generate salt: %v", err)
	}

	// Hash password
	hash := crypto.HashPassword(password, salt)

	// Verify correct password
	if !crypto.VerifyPassword(password, salt, hash) {
		t.Error("Failed to verify correct password")
	}

	// Verify wrong password
	if crypto.VerifyPassword("wrongPassword", salt, hash) {
		t.Error("Incorrectly verified wrong password")
	}

	t.Log("✓ Password verification test passed!")
}

func TestEncryptDecryptPassword(t *testing.T) {
	salt, err := crypto.GenerateSalt()
	if err != nil {
		t.Fatalf("Failed to generate salt: %v", err)
	}

	cryptoService := crypto.NewService("masterPassword", salt)

	originalPassword := "mySecretPassword123!"

	// Encrypt
	encrypted, err := cryptoService.EncryptPassword(originalPassword)
	if err != nil {
		t.Fatalf("Failed to encrypt password: %v", err)
	}

	// Decrypt
	decrypted, err := cryptoService.DecryptPassword(encrypted)
	if err != nil {
		t.Fatalf("Failed to decrypt password: %v", err)
	}

	if decrypted != originalPassword {
		t.Errorf("Expected '%s', got '%s'", originalPassword, decrypted)
	}

	t.Log("✓ Password encrypt/decrypt test passed!")
}
