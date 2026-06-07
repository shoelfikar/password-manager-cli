# Changelog

All notable changes to Password Manager CLI will be documented in this file.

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
8. ✅ **Password Masking** - Passwords ditampilkan sebagai asterisk (*) secara default; gunakan flag `--show-password` / `-s` untuk menampilkan plaintext. Password tetap dapat di-copy ke clipboard walau tersembunyi.

#### Commands
- `init` - Initialize vault with master password
- `add` - Add new credential
- `list` - List all credentials
- `view` - View credential details (supports `--show-password` / `-s`)
- `search` - Search credentials (supports `--show-password` / `-s`)
- `update` - Update existing credential
- `delete` - Delete credential

#### Security
- **Encryption**: AES-256-GCM
- **Key Derivation**: PBKDF2 (100,000 iterations)
- **Salt**: Unique salt per vault, vault salt disimpan di `~/.passmanager/config.json` agar dekripsi stabil antar-run
- **Nonce**: Unique nonce per encryption
- **File Permissions**: 0700 (dir), 0600 (files)
- **Password Masking by Default**: Mencegah shoulder surfing, aman untuk screen sharing dan recording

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

**Search with password shown:**
```bash
./passmanager search gmail -s
# Password: myActualPassword123
```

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
│   ├── cli/         # CLI commands
│   ├── crypto/      # Encryption service
│   ├── models/      # Data models
│   └── storage/     # Storage service
├── pkg/utils/       # Utilities
└── Documentation/   # Docs
```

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

## Contributors

- Password Manager Team

## License

MIT License
