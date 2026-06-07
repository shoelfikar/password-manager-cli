package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/shoelfikar/password-manager/internal/crypto"
	"github.com/shoelfikar/password-manager/internal/models"
)

const (
	DefaultVaultFile  = "vault.enc"
	DefaultConfigFile = "config.json"
	DefaultIndexFile  = "index.json"
	DefaultDirName    = ".passmanager"
)

var (
	ErrVaultNotFound = errors.New("vault not found, please run 'init' first")
	ErrVaultExists   = errors.New("vault already exists")
)

// Storage handles file operations for the vault
type Storage struct {
	vaultPath  string
	configPath string
	indexPath  string
	dirPath    string
}

// NewStorage creates a new storage instance
func NewStorage() (*Storage, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	dirPath := filepath.Join(homeDir, DefaultDirName)
	vaultPath := filepath.Join(dirPath, DefaultVaultFile)
	configPath := filepath.Join(dirPath, DefaultConfigFile)
	indexPath := filepath.Join(dirPath, DefaultIndexFile)

	return &Storage{
		vaultPath:  vaultPath,
		configPath: configPath,
		indexPath:  indexPath,
		dirPath:    dirPath,
	}, nil
}

// Initialize creates the storage directory and config file
func (s *Storage) Initialize(masterPassword string) error {
	// Check if vault already exists
	if s.VaultExists() {
		return ErrVaultExists
	}

	// Create directory
	if err := os.MkdirAll(s.dirPath, 0700); err != nil {
		return err
	}

	// Generate salt for master password
	salt, err := crypto.GenerateSalt()
	if err != nil {
		return err
	}

	// Hash master password
	hash := crypto.HashPassword(masterPassword, salt)

	// Generate vault salt
	vaultSalt, err := crypto.GenerateSalt()
	if err != nil {
		return err
	}

	// Create config with both salts
	config := models.MasterPasswordConfig{
		Hash:       hash,
		Salt:       salt,
		VaultSalt:  vaultSalt,
		Iterations: crypto.PBKDF2Iterations,
	}

	// Save config
	if err := s.saveConfig(&config); err != nil {
		return err
	}

	// Create empty vault
	vault := models.NewVault(vaultSalt)

	// Save vault - use vault salt for encryption
	cryptoService := crypto.NewService(masterPassword, vaultSalt)
	return s.SaveVault(vault, cryptoService)
}

// VaultExists checks if vault file exists
func (s *Storage) VaultExists() bool {
	_, err := os.Stat(s.vaultPath)
	return err == nil
}

// LoadConfig loads the master password configuration
func (s *Storage) LoadConfig() (*models.MasterPasswordConfig, error) {
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return nil, err
	}

	var config models.MasterPasswordConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// saveConfig saves the master password configuration
func (s *Storage) saveConfig(config *models.MasterPasswordConfig) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.configPath, data, 0600)
}

// LoadVault loads and decrypts the vault
func (s *Storage) LoadVault(cryptoService *crypto.Service) (*models.Vault, error) {
	if !s.VaultExists() {
		return nil, ErrVaultNotFound
	}

	// Read encrypted data
	encryptedData, err := os.ReadFile(s.vaultPath)
	if err != nil {
		return nil, err
	}

	// Decrypt vault
	var vault models.Vault
	if err := cryptoService.DecryptJSON(encryptedData, &vault); err != nil {
		return nil, err
	}

	return &vault, nil
}

// SaveVault encrypts and saves the vault, then refreshes the plaintext index so
// `list` stays in sync without needing the master password.
func (s *Storage) SaveVault(vault *models.Vault, cryptoService *crypto.Service) error {
	// Encrypt vault
	encryptedData, err := cryptoService.EncryptJSON(vault)
	if err != nil {
		return err
	}

	// Write to file
	if err := os.WriteFile(s.vaultPath, encryptedData, 0600); err != nil {
		return err
	}

	// Keep the non-secret index in lockstep with the vault.
	return s.SaveIndex(vault)
}

// IndexExists reports whether the plaintext index file is present.
func (s *Storage) IndexExists() bool {
	_, err := os.Stat(s.indexPath)
	return err == nil
}

// SaveIndex writes the non-secret credential index (name/username/url only) as
// plaintext JSON so `list` can read it without the master password.
func (s *Storage) SaveIndex(vault *models.Vault) error {
	data, err := json.MarshalIndent(vault.BuildIndex(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.indexPath, data, 0600)
}

// LoadIndex reads the plaintext credential index.
func (s *Storage) LoadIndex() ([]models.IndexEntry, error) {
	data, err := os.ReadFile(s.indexPath)
	if err != nil {
		return nil, err
	}

	var entries []models.IndexEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// VerifyMasterPassword verifies the master password
func (s *Storage) VerifyMasterPassword(password string) (bool, error) {
	config, err := s.LoadConfig()
	if err != nil {
		return false, err
	}

	return crypto.VerifyPassword(password, config.Salt, config.Hash), nil
}

// GetVaultPath returns the vault file path
func (s *Storage) GetVaultPath() string {
	return s.vaultPath
}

// GetConfigPath returns the config file path
func (s *Storage) GetConfigPath() string {
	return s.configPath
}

// GetDirPath returns the storage directory path
func (s *Storage) GetDirPath() string {
	return s.dirPath
}

// DeleteVault deletes the vault and config (use with caution!)
func (s *Storage) DeleteVault() error {
	return os.RemoveAll(s.dirPath)
}
