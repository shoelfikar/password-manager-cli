# Password Manager CLI

Aplikasi Password Manager berbasis CLI yang dibangun dengan Go, dengan fitur enkripsi AES-256 untuk keamanan credential.

## Fitur

1. **Tambah Credential Baru** - Menambahkan credential baru dengan username dan password
2. **List Credential** - Menampilkan daftar semua credential yang tersimpan
3. **Hint Password** - Menampilkan hint untuk password credential
4. **View Password** - Melihat password credential dengan master password
5. **Enkripsi/Dekripsi** - Password dienkripsi dengan AES-256-GCM
6. **File Storage** - Credential disimpan dalam file terenkripsi
7. **Pencarian & Copy** - Mencari credential dan copy password ke clipboard

## Struktur Project

```
password-manager/
├── cmd/
│   └── passmanager/
│       └── main.go              # Entry point aplikasi
├── internal/
│   ├── models/
│   │   └── credential.go        # Model data credential
│   ├── crypto/
│   │   └── encryption.go        # Service enkripsi/dekripsi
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
│       └── clipboard.go         # Utility untuk clipboard
├── go.mod
├── go.sum
└── README.md
```

## Teknologi

- **Go 1.21+**
- **cobra** - CLI framework
- **crypto/aes** - Enkripsi AES
- **atotto/clipboard** - Copy to clipboard
- **golang.org/x/term** - Password input

## Instalasi

```bash
# Clone repository
git clone <repo-url>
cd password-manager

# Install dependencies
go mod download

# Build
go build -o passmanager cmd/passmanager/main.go

# Install globally (optional)
go install cmd/passmanager/main.go
```

## Setup Awal

Saat pertama kali dijalankan, aplikasi akan meminta Anda membuat master password:

```bash
./passmanager init
```

Master password ini akan digunakan untuk mengenkripsi semua credential Anda.

## Penggunaan

### Tambah Credential Baru

```bash
./passmanager add
# atau dengan flags
./passmanager add --name "Gmail" --username "user@gmail.com" --password "secret123" --hint "my email password"
```

### List Semua Credential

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
# View dengan password tersembunyi (default)
./passmanager view Gmail

# View dengan password ditampilkan
./passmanager view Gmail --show-password
# atau
./passmanager view Gmail -s
```

Secara default, password akan ditampilkan sebagai asterisk (*) untuk keamanan. Gunakan flag `--show-password` atau `-s` untuk menampilkan password dalam plaintext.

**Password tetap dapat di-copy ke clipboard walau tersembunyi.**

### Search Credential

```bash
# Search dengan password tersembunyi (default)
./passmanager search gmail

# Search dengan password ditampilkan
./passmanager search gmail --show-password
# atau
./passmanager search gmail -s
```

### Delete Credential

```bash
./passmanager delete <name>
```

## Keamanan

### Enkripsi
- Master password menggunakan PBKDF2 untuk key derivation (100,000 iterations)
- Credential dienkripsi dengan AES-256-GCM
- Nonce unik untuk setiap credential
- Master password tidak disimpan, hanya hash-nya
- File storage terenkripsi

### Privacy Features
- **Password Masking**: Password ditampilkan sebagai asterisk (*) secara default
- **Clipboard Copy**: Password tetap dapat di-copy walau tersembunyi
- **Show Password Flag**: Gunakan `--show-password` atau `-s` untuk menampilkan password

### Security Tips
1. ✅ Gunakan master password yang kuat (minimal 12 karakter)
2. ✅ Jangan gunakan `--show-password` di tempat umum atau saat screen sharing
3. ✅ Clear clipboard setelah paste password
4. ✅ Backup vault file secara berkala
5. ✅ Jangan share master password dengan siapapun

## File Storage

Credential disimpan di: `~/.passmanager/vault.enc`

**PENTING**: Backup file ini secara berkala dan JANGAN LUPA master password Anda!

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

Unit tests tersedia di direktori `test/`:

```bash
# Run all tests
go test ./test/ -v

# Test coverage
go test ./test/ -cover
```

## Bug Fixes

### v1.0.1 - Decryption Error Fix (2024-01-15)

**Problem:** Error saat decrypt vault karena salt mismatch.

**Solution:** Vault salt sekarang disimpan di config file (`~/.passmanager/config.json`).

**Impact:**
- ✅ Decryption sekarang berfungsi dengan benar
- ⚠️  Vault lama sebelum fix tidak bisa di-decrypt (perlu re-initialize)

Detail lengkap: Lihat [BUGFIX.md](BUGFIX.md)

## Troubleshooting

### Error: "decryption failed"

Jika Anda mengalami decryption error:

1. **Pastikan menggunakan versi terbaru** (v1.0.1+)
2. **Check config file** memiliki `vault_salt`:
   ```bash
   cat ~/.passmanager/config.json | grep vault_salt
   ```
3. **Jika tidak ada vault_salt**, lakukan re-initialize:
   ```bash
   # Backup dulu!
   cp -r ~/.passmanager ~/passmanager-backup

   # Re-initialize
   rm -rf ~/.passmanager
   ./passmanager init
   ```

## License

MIT
