# Password Manager - Blueprint & Implementation Guide

## Project Overview

Password Manager CLI adalah aplikasi command-line untuk mengelola password dengan enkripsi AES-256-GCM. Aplikasi ini dirancang dengan fokus pada keamanan, kemudahan penggunaan, dan portabilitas.

## ✅ Fitur yang Diimplementasikan

### 1. Tambah Credential Baru ✓
- Interactive mode dan flag-based input
- Validasi input
- Enkripsi password dengan AES-256-GCM
- Support untuk: name, username, password, hint, URL, notes
- File: [internal/cli/add.go](internal/cli/add.go)

### 2. List Credential ✓
- Tampilkan semua credentials dalam format tabel
- Menampilkan: No, Name, Username, Hint
- Password disembunyikan untuk keamanan
- File: [internal/cli/list.go](internal/cli/list.go)

### 3. Hint Password ✓
- Setiap credential bisa memiliki hint
- Hint ditampilkan di list dan view
- Membantu mengingat password tanpa expose password asli
- File: [internal/models/credential.go](internal/models/credential.go)

### 4. Input App Password untuk Melihat Password Credential ✓
- Master password verification sebelum operasi apapun
- Secure password input (tanpa echo ke terminal)
- File: [pkg/utils/input.go](pkg/utils/input.go)

### 5. Password Credential Encrypted dan Bisa di Decrypt ✓
- AES-256-GCM encryption
- PBKDF2 key derivation (100,000 iterations)
- Unique nonce per encryption
- File: [internal/crypto/encryption.go](internal/crypto/encryption.go)

### 6. Credential Disimpan di Dalam File dan di Encrypt ✓
- File location: `~/.passmanager/vault.enc`
- Entire vault encrypted dengan master password
- File permissions: 0600 (owner only)
- File: [internal/storage/storage.go](internal/storage/storage.go)

### 7. Dapat Mencari Credential dan Bisa di Copy ✓
- Search by name, username, or URL
- Case-insensitive search
- Copy password to clipboard
- File: [internal/cli/search.go](internal/cli/search.go), [pkg/utils/clipboard.go](pkg/utils/clipboard.go)

## 📁 Struktur Project

```
password-manager/
├── cmd/
│   └── passmanager/
│       └── main.go              # Entry point
├── internal/
│   ├── cli/                     # CLI Commands Layer
│   │   ├── root.go              # Root command & setup
│   │   ├── init.go              # Initialize vault
│   │   ├── add.go               # Add credential
│   │   ├── list.go              # List credentials
│   │   ├── view.go              # View credential
│   │   ├── search.go            # Search credentials
│   │   ├── delete.go            # Delete credential
│   │   └── update.go            # Update credential
│   ├── models/                  # Data Models
│   │   └── credential.go        # Credential, Vault, Config models
│   ├── crypto/                  # Cryptography Service
│   │   └── encryption.go        # AES-256-GCM encryption/decryption
│   └── storage/                 # Storage Service
│       └── storage.go           # File operations & persistence
├── pkg/
│   └── utils/                   # Utilities
│       ├── clipboard.go         # Clipboard operations
│       └── input.go             # Terminal input helpers
├── ARCHITECTURE.md              # Architecture documentation
├── QUICKSTART.md                # Quick start guide
├── BLUEPRINT.md                 # This file
├── README.md                    # Main documentation
├── Makefile                     # Build automation
├── .gitignore                   # Git ignore rules
├── go.mod                       # Go modules
└── go.sum                       # Go checksums
```

## 🏗️ Architecture

### Layer Architecture

```
┌─────────────────────────────────────────┐
│         CLI Layer (Cobra)               │  User interaction
│  - Commands: init, add, list, view...   │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│      Services (Crypto + Storage)        │  Business logic
│  - Encryption/Decryption                │
│  - File operations                      │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         Data Layer (Models)             │  Data structures
│  - Credential, Vault, Config            │
└─────────────────────────────────────────┘
```

### Component Breakdown

#### 1. CLI Layer
**Purpose:** Handle user interaction
- Parse command arguments
- Validate input
- Display output
- Error handling

**Commands:**
- `init` - Initialize vault with master password
- `add` - Add new credential
- `list` - List all credentials
- `view` - View credential details
- `search` - Search credentials
- `update` - Update credential
- `delete` - Delete credential

#### 2. Crypto Service
**Purpose:** Handle all encryption/decryption

**Key Features:**
- AES-256-GCM symmetric encryption
- PBKDF2 key derivation (SHA-256, 100k iterations)
- Random salt generation
- Authenticated encryption (GCM)

**Security Parameters:**
```go
const (
    PBKDF2Iterations = 100000
    KeyLength        = 32  // AES-256
    SaltLength       = 32
    NonceLength      = 12  // GCM standard
)
```

#### 3. Storage Service
**Purpose:** Manage file operations

**Files:**
- `~/.passmanager/vault.enc` - Encrypted credentials
- `~/.passmanager/config.json` - Master password config

**Operations:**
- Initialize vault
- Load/Save vault
- Verify master password
- File permission management

#### 4. Models
**Purpose:** Data structures

**Credential:**
```go
type Credential struct {
    ID        string
    Name      string
    Username  string
    Password  string    // encrypted
    Hint      string
    URL       string
    Notes     string
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

**Vault:**
```go
type Vault struct {
    Version     string
    Salt        []byte
    Credentials []Credential
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

## 🔐 Security Design

### 1. Master Password Flow

```
User Input Password
    ↓
PBKDF2 (SHA-256, 100k iterations) + Salt
    ↓
32-byte Derived Key
    ↓
Used for AES-256 Encryption
```

### 2. Credential Encryption Flow

```
Credential Password (plaintext)
    ↓
AES-256-GCM Encrypt (with derived key + unique nonce)
    ↓
Encrypted bytes
    ↓
Base64 Encode
    ↓
Store in Vault
```

### 3. Vault Encryption Flow

```
Vault Object (contains all credentials)
    ↓
JSON Serialize
    ↓
AES-256-GCM Encrypt
    ↓
Write to vault.enc file
```

### Security Features

✅ **Implemented:**
- AES-256-GCM authenticated encryption
- PBKDF2 slow key derivation (100,000 iterations)
- Unique salt per vault
- Unique nonce per encryption
- Secure password input (no echo)
- File permissions (0700 dir, 0600 files)
- Constant-time password comparison

❌ **Not Implemented (Future):**
- Two-factor authentication
- Hardware security key support
- Auto-lock after timeout
- Password strength meter
- Audit logging

## 🔄 Data Flow Examples

### Example 1: Adding Credential

```
1. User: ./passmanager add
2. CLI: Prompt for credential details
3. User: Enter name, username, password, etc.
4. CLI: Prompt for master password
5. User: Enter master password
6. Storage: Verify master password
7. Storage: Load encrypted vault
8. Crypto: Decrypt vault with derived key
9. Crypto: Encrypt new credential password
10. Models: Add credential to vault
11. Crypto: Encrypt updated vault
12. Storage: Save to vault.enc
13. CLI: Display success message
```

### Example 2: Viewing Credential

```
1. User: ./passmanager view Gmail
2. CLI: Prompt for master password
3. User: Enter master password
4. Storage: Verify master password
5. Storage: Load encrypted vault
6. Crypto: Decrypt vault
7. Models: Find credential by name
8. Crypto: Decrypt credential password
9. CLI: Display credential details
10. CLI: Ask if copy to clipboard
11. User: Press 'y'
12. Utils: Copy password to clipboard
13. CLI: Display success message
```

## 📦 Dependencies

### Core Dependencies

```go
require (
    github.com/spf13/cobra v1.8.0          // CLI framework
    github.com/atotto/clipboard v0.1.4     // Clipboard ops
    golang.org/x/crypto v0.17.0            // Crypto functions
    golang.org/x/term v0.15.0              // Terminal ops
)
```

### Why These Dependencies?

1. **cobra** - Industry standard CLI framework
   - Easy command structure
   - Built-in help generation
   - Flag parsing

2. **clipboard** - Cross-platform clipboard
   - Works on macOS, Linux, Windows
   - Simple API

3. **golang.org/x/crypto** - Official crypto package
   - PBKDF2 implementation
   - Secure random generation
   - Well-tested and maintained

4. **golang.org/x/term** - Terminal handling
   - Secure password input
   - No echo to terminal

## 🚀 Build & Run

### Build

```bash
# Using go build
go build -o passmanager cmd/passmanager/main.go

# Using Makefile
make build
```

### Run

```bash
# Initialize vault
./passmanager init

# Add credential
./passmanager add

# List credentials
./passmanager list

# View credential
./passmanager view Gmail

# Search
./passmanager search gmail

# Update
./passmanager update Gmail

# Delete
./passmanager delete Gmail
```

### Install Globally

```bash
# Install to $GOPATH/bin
go install cmd/passmanager/main.go

# Then use anywhere
passmanager list
```

## 🧪 Testing Strategy

### Unit Tests (To Implement)

```go
// crypto/encryption_test.go
- TestEncryptDecrypt
- TestKeyDerivation
- TestPasswordVerification
- TestSaltGeneration

// models/credential_test.go
- TestNewCredential
- TestVaultOperations
- TestSearch
- TestFindByName

// storage/storage_test.go
- TestInitialize
- TestLoadSaveVault
- TestVerifyPassword
```

### Integration Tests (To Implement)

```go
// cli/integration_test.go
- TestFullWorkflow
- TestAddAndView
- TestSearchAndCopy
- TestUpdateAndDelete
```

## 📝 Code Quality

### Best Practices Implemented

✅ Clear separation of concerns (layered architecture)
✅ Error handling di setiap layer
✅ Secure by default (file permissions, encryption)
✅ User-friendly error messages
✅ Consistent naming conventions
✅ Documentation comments
✅ No hardcoded secrets
✅ Input validation

### Code Organization

```
internal/     # Private code, cannot be imported
pkg/          # Public code, can be imported
cmd/          # Entry points for binaries
```

## 🔮 Future Enhancements

### Phase 2 Features

1. **Password Generator**
   ```bash
   passmanager generate --length 16 --symbols --numbers
   ```

2. **Import/Export**
   ```bash
   passmanager export --format json
   passmanager import --file passwords.json
   ```

3. **Categories/Tags**
   ```go
   type Credential struct {
       // ...existing fields
       Tags     []string
       Category string
   }
   ```

4. **Password Strength Checker**
   - Entropy calculation
   - Common password detection
   - Breach database check (haveibeenpwned API)

5. **Auto-lock Clipboard**
   - Clear clipboard after N seconds
   - Configurable timeout

6. **Multi-vault Support**
   ```bash
   passmanager --vault work list
   passmanager --vault personal list
   ```

7. **Cloud Sync** (Optional)
   - Encrypted sync to cloud storage
   - Conflict resolution
   - Version control

### Phase 3 Features

1. **Web Interface**
   - REST API
   - Web UI
   - Browser extension

2. **Mobile App**
   - iOS app
   - Android app
   - Sync with CLI

3. **Team Features**
   - Shared vaults
   - Access control
   - Audit logs

## 📚 Documentation

- [README.md](README.md) - Main documentation
- [QUICKSTART.md](QUICKSTART.md) - Quick start guide
- [ARCHITECTURE.md](ARCHITECTURE.md) - Detailed architecture
- [BLUEPRINT.md](BLUEPRINT.md) - This file (implementation guide)

## 🎯 Success Criteria

✅ All 7 required features implemented
✅ Secure encryption (AES-256-GCM)
✅ User-friendly CLI interface
✅ Clean code architecture
✅ Comprehensive documentation
✅ Cross-platform compatibility
✅ File-based storage
✅ Master password protection

## 📊 Project Statistics

```
Total Files: 19
Go Files: 11
Documentation: 4
Configuration: 2

Lines of Code (estimated):
- Go code: ~1,500 lines
- Documentation: ~1,000 lines
- Total: ~2,500 lines
```

## 🤝 Contributing Guidelines (Future)

1. Fork the repository
2. Create feature branch
3. Write tests
4. Implement feature
5. Update documentation
6. Submit pull request

## 📄 License

MIT License - See LICENSE file

## 🎓 Learning Outcomes

Dengan mengikuti blueprint ini, Anda akan belajar:

1. **Go Programming**
   - CLI development dengan Cobra
   - File I/O operations
   - Error handling patterns
   - Package organization

2. **Security**
   - AES encryption
   - Key derivation (PBKDF2)
   - Secure password handling
   - File permissions

3. **Software Architecture**
   - Layered architecture
   - Separation of concerns
   - Clean code principles
   - Testing strategies

4. **DevOps**
   - Build automation (Makefile)
   - Dependency management (Go modules)
   - Cross-platform development

## 🚦 Getting Started

1. **Read Documentation**
   - Start with [README.md](README.md)
   - Then [QUICKSTART.md](QUICKSTART.md)
   - Deep dive into [ARCHITECTURE.md](ARCHITECTURE.md)

2. **Build the Project**
   ```bash
   make deps
   make build
   ```

3. **Try It Out**
   ```bash
   ./passmanager init
   ./passmanager add
   ./passmanager list
   ```

4. **Understand the Code**
   - Start from [cmd/passmanager/main.go](cmd/passmanager/main.go)
   - Follow the flow through CLI → Service → Models
   - Read comments in each file

5. **Extend It**
   - Add new features
   - Write tests
   - Improve documentation

---

**Happy Coding! 🎉**
