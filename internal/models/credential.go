package models

import "time"

// Credential represents a single password entry
type Credential struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`     // e.g., "Gmail", "GitHub"
	Username  string    `json:"username"` // username or email
	Password  string    `json:"password"` // will be encrypted
	Hint      string    `json:"hint"`     // password hint
	URL       string    `json:"url"`      // optional website URL
	Notes     string    `json:"notes"`    // additional notes
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Vault represents the encrypted storage container
type Vault struct {
	Version     string       `json:"version"`     // vault format version
	Salt        []byte       `json:"salt"`        // salt for key derivation
	Credentials []Credential `json:"credentials"` // list of credentials
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// IndexEntry is the non-secret subset of a Credential, stored UNENCRYPTED in
// index.json so `list` can run without the master password. It deliberately
// omits Password, Hint, and Notes — only name, username, and URL are exposed.
type IndexEntry struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Username  string    `json:"username"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BuildIndex projects a vault's credentials into the non-secret index entries.
func (v *Vault) BuildIndex() []IndexEntry {
	entries := make([]IndexEntry, 0, len(v.Credentials))
	for _, c := range v.Credentials {
		entries = append(entries, IndexEntry{
			ID:        c.ID,
			Name:      c.Name,
			Username:  c.Username,
			URL:       c.URL,
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
		})
	}
	return entries
}

// MasterPassword configuration
type MasterPasswordConfig struct {
	Hash       []byte `json:"hash"`       // PBKDF2 hash of master password
	Salt       []byte `json:"salt"`       // salt for master password
	VaultSalt  []byte `json:"vault_salt"` // salt for vault encryption
	Iterations int    `json:"iterations"` // PBKDF2 iterations
}

// NewCredential creates a new credential with generated ID
func NewCredential(name, username, password, hint, url, notes string) *Credential {
	now := time.Now()
	return &Credential{
		ID:        generateID(),
		Name:      name,
		Username:  username,
		Password:  password,
		Hint:      hint,
		URL:       url,
		Notes:     notes,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// NewVault creates a new empty vault
func NewVault(salt []byte) *Vault {
	now := time.Now()
	return &Vault{
		Version:     "1.0",
		Salt:        salt,
		Credentials: []Credential{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// generateID generates a unique ID for credentials
func generateID() string {
	return time.Now().Format("20060102150405")
}

// Update updates the credential's UpdatedAt timestamp
func (c *Credential) Update() {
	c.UpdatedAt = time.Now()
}

// Update updates the vault's UpdatedAt timestamp
func (v *Vault) Update() {
	v.UpdatedAt = time.Now()
}

// AddCredential adds a credential to the vault
func (v *Vault) AddCredential(cred *Credential) {
	v.Credentials = append(v.Credentials, *cred)
	v.Update()
}

// RemoveCredential removes a credential by name
func (v *Vault) RemoveCredential(name string) bool {
	for i, cred := range v.Credentials {
		if cred.Name == name {
			v.Credentials = append(v.Credentials[:i], v.Credentials[i+1:]...)
			v.Update()
			return true
		}
	}
	return false
}

// FindByName finds a credential by exact name
func (v *Vault) FindByName(name string) (*Credential, bool) {
	for i := range v.Credentials {
		if v.Credentials[i].Name == name {
			return &v.Credentials[i], true
		}
	}
	return nil, false
}

// Search finds credentials matching a query (case-insensitive)
func (v *Vault) Search(query string) []Credential {
	results := []Credential{}
	queryLower := toLower(query)

	for _, cred := range v.Credentials {
		if contains(toLower(cred.Name), queryLower) ||
			contains(toLower(cred.Username), queryLower) ||
			contains(toLower(cred.URL), queryLower) {
			results = append(results, cred)
		}
	}

	return results
}

// Helper functions
func toLower(s string) string {
	result := make([]rune, len(s))
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			result[i] = r + 32
		} else {
			result[i] = r
		}
	}
	return string(result)
}

func contains(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(substr) > len(s) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
