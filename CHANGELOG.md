# Changelog

All notable changes to Password Manager CLI will be documented in this file.

## [1.1.0] - 2024-01-15

### Added - Password Masking Feature

#### New Features
- **Password Masking by Default**: Password sekarang ditampilkan sebagai asterisk (*) secara default untuk keamanan
- **--show-password Flag**: Flag baru untuk menampilkan password dalam plaintext
- **Copy Regardless**: Password tetap dapat di-copy ke clipboard walau tersembunyi

#### Commands Updated
- `view` command: Added `--show-password` / `-s` flag
- `search` command: Added `--show-password` / `-s` flag

#### Security Enhancements
- Default behavior sekarang lebih aman (password hidden)
- Mencegah shoulder surfing
- Safe untuk screen sharing dan recording
- Visual hint untuk user: "(use --show-password flag to reveal)"

#### Examples

**View with password masked (default):**
```bash
./passmanager view Gmail
# Password: ****************
```

**View with password shown:**
```bash
./passmanager view Gmail --show-password
# Password: myActualPassword123
```

**Search with password masked (default):**
```bash
./passmanager search gmail
# Password: ****************
```

**Search with password shown:**
```bash
./passmanager search gmail -s
# Password: myActualPassword123
```

#### Documentation
- Added [FEATURE_PASSWORD_MASKING.md](FEATURE_PASSWORD_MASKING.md) - Complete feature documentation
- Updated [README.md](README.md) - Usage examples and security tips
- Updated [QUICKSTART.md](QUICKSTART.md) - Quick start examples

#### Technical Details
- New function: `maskPassword()` in `view.go` and `search.go`
- Flag implementation using cobra's `BoolVarP`
- Backward compatible (no breaking changes)

---

## [1.0.1] - 2024-01-15

### Fixed - Decryption Error

#### Bug Fix
- **Critical bug fixed**: Decryption error karena salt mismatch
- **Root cause**: Vault salt tidak disimpan di config file
- **Solution**: Vault salt sekarang disimpan di `~/.passmanager/config.json`

#### Files Changed
- `internal/models/credential.go` - Added `VaultSalt` field to config
- `internal/storage/storage.go` - Store vault salt in config
- `internal/cli/*.go` - Use `VaultSalt` instead of `Salt` (6 files)

#### Testing
- Added `test/crypto_test.go` - Unit tests for crypto functions
- All tests passing ✓

#### Migration
⚠️ **Important**: Existing vaults sebelum fix tidak bisa di-decrypt
- Harus re-initialize vault
- Backup data penting sebelum update

#### Documentation
- Added [BUGFIX.md](BUGFIX.md) - Detailed bug fix documentation
- Updated [README.md](README.md) - Troubleshooting section

---

## [1.0.0] - 2024-01-15

### Initial Release

#### Features Implemented
1. ✅ **Tambah Credential Baru** - Add new credentials with encryption
2. ✅ **List Credential** - List all stored credentials
3. ✅ **Hint Password** - Password hints for each credential
4. ✅ **View Password** - View credential details with master password
5. ✅ **Enkripsi/Dekripsi** - AES-256-GCM encryption for all passwords
6. ✅ **File Storage** - Encrypted vault stored in `~/.passmanager/vault.enc`
7. ✅ **Search & Copy** - Search credentials and copy to clipboard

#### Commands
- `init` - Initialize vault with master password
- `add` - Add new credential
- `list` - List all credentials
- `view` - View credential details
- `search` - Search credentials
- `update` - Update existing credential
- `delete` - Delete credential

#### Security
- **Encryption**: AES-256-GCM
- **Key Derivation**: PBKDF2 (100,000 iterations)
- **Salt**: Unique salt per vault
- **Nonce**: Unique nonce per encryption
- **File Permissions**: 0700 (dir), 0600 (files)

#### Technology Stack
- Go 1.21+
- cobra 1.8.0 (CLI framework)
- atotto/clipboard 0.1.4 (Clipboard operations)
- golang.org/x/crypto 0.17.0 (Cryptography)
- golang.org/x/term 0.15.0 (Terminal operations)

#### Documentation
- [README.md](README.md) - Main documentation
- [QUICKSTART.md](QUICKSTART.md) - Quick start guide
- [ARCHITECTURE.md](ARCHITECTURE.md) - Architecture details
- [BLUEPRINT.md](BLUEPRINT.md) - Implementation guide
- [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) - Project summary

#### Project Structure
```
password-manager/
├── cmd/passmanager/main.go
├── internal/
│   ├── cli/         # 8 CLI commands
│   ├── crypto/      # Encryption service
│   ├── models/      # Data models
│   └── storage/     # Storage service
├── pkg/utils/       # Utilities
└── Documentation/   # 5+ docs
```

---

## Version History Summary

| Version | Date | Description |
|---------|------|-------------|
| 1.1.0 | 2024-01-15 | Password masking feature |
| 1.0.1 | 2024-01-15 | Decryption bug fix |
| 1.0.0 | 2024-01-15 | Initial release |

---

## Upcoming Features

### Planned for v1.2.0
- [ ] Password generator
- [ ] Import/Export functionality
- [ ] Password strength checker
- [ ] Configurable clipboard auto-clear

### Planned for v2.0.0
- [ ] Multi-vault support
- [ ] Cloud sync (optional)
- [ ] Two-factor authentication
- [ ] Audit logging

---

## Migration Guide

### From 1.0.0 to 1.0.1
⚠️ **Breaking**: Vault salt storage changed
- Backup: `cp -r ~/.passmanager ~/passmanager-backup`
- Re-initialize: `rm -rf ~/.passmanager && ./passmanager init`
- Re-add credentials manually

### From 1.0.1 to 1.1.0
✅ **Non-breaking**: Fully backward compatible
- No migration needed
- New flag available: `--show-password`
- Old behavior available with flag

---

## Contributors

- Password Manager Team

## License

MIT License
