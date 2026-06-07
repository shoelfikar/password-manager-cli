# Password Manager CLI

A CLI-based Password Manager application built with Go, featuring AES-256 encryption for credential security.

## Features

1. **Add New Credential** - Add new credentials with username and password
2. **List Credentials** - Display a list of all stored credentials
3. **Password Hint** - Show hint for credential password
4. **View Password** - View credential password with master password
5. **Encryption/Decryption** - Passwords encrypted with AES-256-GCM
6. **File Storage** - Credentials stored in encrypted file
7. **Search & Copy** - Search credentials and copy password to clipboard

## Project Structure

```
password-manager/
├── cmd/
│   └── passmanager/
│       └── main.go              # Application entry point
├── internal/
│   ├── models/
│   │   └── credential.go        # Credential data model
│   ├── crypto/
│   │   └── encryption.go        # Encryption/decryption service
│   ├── storage/
│   │   └── storage.go           # File operations & persistence
│   └── cli/
│       ├── root.go              # Root command
│       ├── add.go               # Command: add credential
│       ├── list.go              # Command: list credentials
│       ├── view.go              # Command: view password
│       ├── search.go            # Command: search credential
│       └── delete.go            # Command: delete credential
├── pkg/
│   └── utils/
│       └── clipboard.go         # Clipboard utility
├── go.mod
├── go.sum
└── README.md
```

## Technologies

- **Go 1.21+**
- **cobra** - CLI framework
- **crypto/aes** - AES encryption
- **atotto/clipboard** - Copy to clipboard
- **golang.org/x/term** - Password input

## Installation

### One-liner (Linux/macOS)

Downloads the latest release for your OS/arch, verifies the SHA-256 checksum, and installs the binary to `/usr/local/bin`:

```bash
curl -fsSL https://raw.githubusercontent.com/shoelfikar/password-manager/main/scripts/passmanager.sh | sudo bash

# Pin a specific version:
curl -fsSL https://raw.githubusercontent.com/shoelfikar/password-manager/main/scripts/passmanager.sh | sudo VERSION=v1.0.2 bash

# Install without sudo (user-local bin on your PATH):
curl -fsSL https://raw.githubusercontent.com/shoelfikar/password-manager/main/scripts/passmanager.sh | BIN_DIR="$HOME/.local/bin" bash
```

### go install

```bash
go install github.com/shoelfikar/password-manager/cmd/passmanager@latest
```

### Windows

Download the `.zip` for your architecture from the [releases page](https://github.com/shoelfikar/password-manager/releases), extract `passmanager.exe`, and add it to your `PATH`.

### From source

```bash
git clone https://github.com/shoelfikar/password-manager
cd password-manager
make build          # -> ./passmanager
# or install globally:
go install ./cmd/passmanager
```

## Initial Setup

When run for the first time, the application will prompt you to create a master password:

```bash
./passmanager init
```

This master password will be used to encrypt all your credentials.

## Usage

### Add New Credential

```bash
./passmanager add
# or with flags
./passmanager add --name "Gmail" --username "user@gmail.com" --password "secret123" --hint "my email password"
```

### List All Credentials

```bash
./passmanager list
```

Output:
```
ID  | Name          | Username           | Hint
----|---------------|--------------------|-----------------
1   | Gmail         | user@gmail.com     | my email password
2   | GitHub        | myusername         | code repository
```

### View Password

```bash
# View with hidden password (default)
./passmanager view Gmail

# View with password shown
./passmanager view Gmail --show-password
# or
./passmanager view Gmail -s
```

By default, the password will be displayed as asterisks (*) for security. Use the `--show-password` or `-s` flag to display the password in plaintext.

**Password can still be copied to clipboard even when hidden.**

### Search Credential

```bash
# Search with hidden password (default)
./passmanager search gmail

# Search with password shown
./passmanager search gmail --show-password
# or
./passmanager search gmail -s
```

### Delete Credential

```bash
./passmanager delete <name>
```

## Security

### Encryption
- Master password uses PBKDF2 for key derivation (100,000 iterations)
- Credentials encrypted with AES-256-GCM
- Unique nonce for each credential
- Master password not stored, only its hash
- Encrypted file storage

### Privacy Features
- **Password Masking**: Password displayed as asterisks (*) by default
- **Clipboard Copy**: Password can still be copied even when hidden
- **Show Password Flag**: Use `--show-password` or `-s` to display password

### Security Tips
1. ✅ Use a strong master password (minimum 12 characters)
2. ✅ Don't use `--show-password` in public places or during screen sharing
3. ✅ Clear clipboard after pasting password
4. ✅ Backup vault file regularly
5. ✅ Don't share master password with anyone

## File Storage

The vault location is resolved cross-platform via `os.UserHomeDir()`, so it lives in the home directory regardless of where the binary is installed:

| OS | Directory |
|----|-----------|
| macOS / Linux | `~/.passmanager/` |
| Windows | `%USERPROFILE%\.passmanager\` (e.g. `C:\Users\you\.passmanager\`) |

Files inside (all `0600`, directory `0700` on Unix):

- `vault.enc` — AES-256-GCM ciphertext of your credentials
- `config.json` — salts + PBKDF2 hash of the master password (never the password itself)
- `index.json` — plaintext list of names/usernames only (no passwords), for fast `list`

**IMPORTANT**: Backup `~/.passmanager/` regularly and DON'T FORGET your master password!

## Development

```bash
# Run
go run cmd/passmanager/main.go

# Test
go test ./test/ -v

# Build
go build -o passmanager cmd/passmanager/main.go
```

## Testing

Unit tests are available in the `test/` directory:

```bash
# Run all tests
go test ./test/ -v

# Test coverage
go test ./test/ -cover
```

## Bug Fixes

### v1.0.1 - Decryption Error Fix (2024-01-15)

**Problem:** Error during vault decryption due to salt mismatch.

**Solution:** Vault salt is now stored in config file (`~/.passmanager/config.json`).

**Impact:**
- ✅ Decryption now works correctly
- ⚠️  Old vault files before fix cannot be decrypted (need to re-initialize)

Full details: See [BUGFIX.md](BUGFIX.md)

## Troubleshooting

### Error: "decryption failed"

If you experience a decryption error:

1. **Make sure you're using the latest version** (v1.0.1+)
2. **Check config file** has `vault_salt`:
   ```bash
   cat ~/.passmanager/config.json | grep vault_salt
   ```
3. **If vault_salt is missing**, perform re-initialization:
   ```bash
   # Backup first!
   cp -r ~/.passmanager ~/passmanager-backup

   # Re-initialize
   rm -rf ~/.passmanager
   ./passmanager init
   ```

## License

MIT
