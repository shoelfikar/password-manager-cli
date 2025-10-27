# Architecture Documentation

## Overview

Password Manager adalah aplikasi CLI yang menggunakan arsitektur berlapis (layered architecture) untuk pemisahan tanggung jawab yang jelas.

## Layer Architecture

```
┌─────────────────────────────────────────┐
│         CLI Layer (Cobra)               │
│  - User interaction                     │
│  - Command handling                     │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         Business Logic Layer            │
│  - Credential management                │
│  - Validation                           │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         Service Layer                   │
│  ┌─────────────┐    ┌─────────────┐    │
│  │   Crypto    │    │  Storage    │    │
│  │  Service    │    │  Service    │    │
│  └─────────────┘    └─────────────┘    │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         Data Layer                      │
│  - Models                               │
│  - File System                          │
└─────────────────────────────────────────┘
```

## Components

### 1. CLI Layer (`internal/cli/`)

Menangani interaksi dengan user menggunakan Cobra framework.

**Files:**
- `root.go` - Root command dan setup
- `init.go` - Initialize vault dengan master password
- `add.go` - Tambah credential baru
- `list.go` - List semua credentials
- `view.go` - View credential detail dan password
- `search.go` - Search credentials
- `delete.go` - Delete credential
- `update.go` - Update credential

**Responsibilities:**
- Parse command-line arguments
- Validate user input
- Display output ke user
- Handle errors dengan user-friendly messages

### 2. Models Layer (`internal/models/`)

Data models untuk aplikasi.

**Structs:**
- `Credential` - Represents single password entry
  - ID, Name, Username, Password (encrypted)
  - Hint, URL, Notes
  - CreatedAt, UpdatedAt timestamps

- `Vault` - Container untuk semua credentials
  - Version, Salt
  - Credentials array
  - CreatedAt, UpdatedAt

- `MasterPasswordConfig` - Master password configuration
  - Hash, Salt, Iterations

**Methods:**
- CRUD operations untuk credentials
- Search dan filter functionality

### 3. Crypto Service (`internal/crypto/`)

Handles semua enkripsi dan dekripsi.

**Key Features:**
- **AES-256-GCM** encryption untuk credentials
- **PBKDF2** key derivation untuk master password
- **Random salt** generation untuk setiap vault
- **Unique nonce** untuk setiap encrypted credential

**Security Parameters:**
- Key Length: 32 bytes (AES-256)
- Salt Length: 32 bytes
- PBKDF2 Iterations: 100,000
- Nonce Length: 12 bytes (GCM standard)

**Methods:**
- `NewService(password, salt)` - Create crypto service dengan derived key
- `Encrypt(plaintext)` - Encrypt data dengan AES-GCM
- `Decrypt(ciphertext)` - Decrypt data
- `EncryptJSON(data)` - Encrypt JSON-serializable objects
- `DecryptJSON(data, v)` - Decrypt dan unmarshal JSON
- `HashPassword(password, salt)` - Hash master password
- `VerifyPassword(password, salt, hash)` - Verify master password

### 4. Storage Service (`internal/storage/`)

Manages file operations dan persistence.

**File Structure:**
```
~/.passmanager/
├── vault.enc      # Encrypted credentials
└── config.json    # Master password config (hash + salt)
```

**Methods:**
- `Initialize(masterPassword)` - Setup vault pertama kali
- `LoadVault(cryptoService)` - Load dan decrypt vault
- `SaveVault(vault, cryptoService)` - Encrypt dan save vault
- `VerifyMasterPassword(password)` - Verify master password
- `VaultExists()` - Check if vault sudah ada

**File Permissions:**
- Directory: `0700` (owner only)
- Files: `0600` (owner read/write only)

### 5. Utilities (`pkg/utils/`)

Helper functions untuk aplikasi.

**clipboard.go:**
- Copy/paste ke system clipboard
- Cross-platform support (via atotto/clipboard)

**input.go:**
- `ReadPassword()` - Read password tanpa echo
- `ReadPasswordWithConfirm()` - Read password dengan konfirmasi
- `ReadInput()` - Read normal input
- `Confirm()` - Yes/no confirmation

## Security Design

### 1. Master Password

```
User Input → PBKDF2 (100k iterations) → Derived Key (32 bytes)
                ↓
         Used for AES-256
```

Master password:
- Never stored in plaintext
- Only hash stored untuk verification
- Derived key used untuk encrypt/decrypt vault

### 2. Credential Encryption

```
Credential Password → JSON → AES-256-GCM Encrypt → Base64 → Store
                                   ↓
                            Unique Nonce
```

Setiap credential password:
- Encrypted dengan AES-256-GCM
- Unique nonce untuk setiap enkripsi
- Authenticated encryption (GCM provides authentication)
- Stored sebagai base64 encoded string

### 3. Vault Encryption

```
Vault Object → JSON → AES-256-GCM Encrypt → vault.enc file
```

Entire vault:
- Encrypted dengan derived key dari master password
- Vault salt stored dalam encrypted vault
- Version info untuk future compatibility

### 4. Key Derivation

```
Master Password + Salt → PBKDF2 (SHA-256, 100k iterations) → 32-byte Key
```

Benefits:
- Slow key derivation (protection against brute force)
- Unique salt per vault
- Industry-standard parameters

## Data Flow

### Adding New Credential

```
1. User Input (CLI)
   ↓
2. Verify Master Password
   ↓
3. Load & Decrypt Vault
   ↓
4. Encrypt New Credential Password
   ↓
5. Add to Vault
   ↓
6. Encrypt & Save Vault
   ↓
7. Confirm Success
```

### Viewing Credential

```
1. User Input Credential Name
   ↓
2. Verify Master Password
   ↓
3. Load & Decrypt Vault
   ↓
4. Find Credential
   ↓
5. Decrypt Password
   ↓
6. Display to User
   ↓
7. Optional: Copy to Clipboard
```

## Error Handling

1. **Vault Not Found** - Guide user ke `init` command
2. **Wrong Master Password** - Clear error message
3. **Credential Not Found** - Suggest using `search`
4. **Decryption Failed** - Indicate corruption atau wrong password
5. **File Permission Errors** - Clear instructions

## Future Enhancements

1. **Password Generation** - Built-in password generator
2. **Import/Export** - Backup/restore functionality
3. **Multiple Vaults** - Support for multiple vault files
4. **Password Strength Checker** - Validate password strength
5. **Auto-lock** - Auto-clear clipboard after timeout
6. **Two-Factor Auth** - Additional security layer
7. **Cloud Sync** - Optional encrypted cloud backup
8. **Password History** - Track password changes
9. **Tagging System** - Organize credentials with tags
10. **Audit Log** - Track access to credentials

## Testing Strategy

1. **Unit Tests**
   - Crypto functions
   - Model operations
   - Input validation

2. **Integration Tests**
   - CLI commands
   - Storage operations
   - End-to-end flows

3. **Security Tests**
   - Encryption/decryption
   - Key derivation
   - File permissions

## Dependencies

- `github.com/spf13/cobra` - CLI framework
- `github.com/atotto/clipboard` - Clipboard operations
- `golang.org/x/crypto` - Cryptographic functions
- `golang.org/x/term` - Terminal operations
