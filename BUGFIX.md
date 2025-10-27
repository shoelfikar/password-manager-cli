# Bug Fix: Decryption Error

## Problem Description

Terjadi error saat melakukan decrypt vault dan credential karena **salt mismatch**.

### Root Cause

Aplikasi menggunakan dua jenis salt yang berbeda:
1. **Master Password Salt** - untuk verify master password
2. **Vault Salt** - untuk encrypt/decrypt vault data

**Bug:** Vault salt tidak disimpan di config file, sehingga:
- Saat `Initialize()`: menggunakan vault salt untuk encrypt
- Saat `LoadVault()`: menggunakan master password salt untuk decrypt
- Result: **Decryption failed** karena salt yang berbeda menghasilkan key yang berbeda

### Error Flow

```
Initialize:
  Master Password + Vault Salt → Key A → Encrypt Vault ✓

LoadVault (WRONG):
  Master Password + Master Password Salt → Key B → Decrypt Vault ✗
  (Key A ≠ Key B → Decryption Failed!)
```

## Solution

### 1. Update MasterPasswordConfig Model

**File:** `internal/models/credential.go`

Menambahkan field `VaultSalt` ke config:

```go
type MasterPasswordConfig struct {
    Hash       []byte `json:"hash"`        // PBKDF2 hash of master password
    Salt       []byte `json:"salt"`        // salt for master password
    VaultSalt  []byte `json:"vault_salt"`  // ← NEW: salt for vault encryption
    Iterations int    `json:"iterations"`  // PBKDF2 iterations
}
```

### 2. Update Storage Initialize

**File:** `internal/storage/storage.go`

Menyimpan vault salt ke config file:

```go
// Generate vault salt
vaultSalt, err := crypto.GenerateSalt()
if err != nil {
    return err
}

// Create config with both salts
config := models.MasterPasswordConfig{
    Hash:       hash,
    Salt:       salt,
    VaultSalt:  vaultSalt,  // ← Store vault salt
    Iterations: crypto.PBKDF2Iterations,
}
```

### 3. Update All CLI Commands

**Files:** `internal/cli/*.go`

Replace semua `config.Salt` dengan `config.VaultSalt` saat membuat crypto service:

```go
// BEFORE (WRONG):
cryptoService := crypto.NewService(masterPassword, config.Salt)

// AFTER (CORRECT):
cryptoService := crypto.NewService(masterPassword, config.VaultSalt)
```

**Files yang di-update:**
- `internal/cli/add.go`
- `internal/cli/list.go`
- `internal/cli/view.go`
- `internal/cli/search.go`
- `internal/cli/delete.go`
- `internal/cli/update.go`

## Fixed Flow

```
Initialize:
  Master Password + Vault Salt → Key A → Encrypt Vault ✓
  Store vault_salt in config.json

LoadVault (CORRECT):
  Load vault_salt from config.json
  Master Password + Vault Salt → Key A → Decrypt Vault ✓
  (Same Key → Decryption Success!)
```

## Verification

### Unit Tests

Created `test/crypto_test.go` dengan 3 test cases:

1. **TestEncryptDecryptVault** - Test encrypt/decrypt entire vault
2. **TestPasswordVerification** - Test master password verification
3. **TestEncryptDecryptPassword** - Test encrypt/decrypt individual password

**Result:** All tests PASSED ✓

```bash
$ go test ./test/ -v

=== RUN   TestEncryptDecryptVault
    crypto_test.go:36: Encrypted vault size: 461 bytes
    crypto_test.go:58: ✓ Encrypt/Decrypt test passed!
--- PASS: TestEncryptDecryptVault (0.03s)

=== RUN   TestPasswordVerification
    crypto_test.go:83: ✓ Password verification test passed!
--- PASS: TestPasswordVerification (0.05s)

=== RUN   TestEncryptDecryptPassword
    crypto_test.go:112: ✓ Password encrypt/decrypt test passed!
--- PASS: TestEncryptDecryptPassword (0.01s)

PASS
ok  	github.com/yourusername/password-manager/test	0.549s
```

### Manual Testing Steps

1. **Clean old vault:**
   ```bash
   rm -rf ~/.passmanager
   ```

2. **Initialize new vault:**
   ```bash
   ./passmanager init
   # Enter master password: test123
   ```

3. **Verify config contains vault_salt:**
   ```bash
   cat ~/.passmanager/config.json | grep vault_salt
   # Should show: "vault_salt": [byte array]
   ```

4. **Add credential:**
   ```bash
   ./passmanager add
   # Enter details
   # Should succeed without decrypt error
   ```

5. **List credentials:**
   ```bash
   ./passmanager list
   # Should show credential without decrypt error
   ```

6. **View credential:**
   ```bash
   ./passmanager view <name>
   # Should decrypt and show password correctly
   ```

## Security Impact

### Before Fix
- ❌ Decryption failed
- ❌ Cannot access credentials
- ❌ Potential data loss if vault salt unknown

### After Fix
- ✅ Decryption works correctly
- ✅ Vault salt stored safely in config
- ✅ No security compromise (salt is not secret, it's meant to be stored)

### Security Notes

**Is it safe to store vault salt in plaintext?**

**YES.** Salt is designed to be stored alongside the ciphertext. From security perspective:

- **Salt purpose:** Prevent rainbow table attacks and ensure unique keys
- **Salt is NOT secret:** It's public information
- **Key derivation:** Security comes from PBKDF2 + strong password + salt
- **Standard practice:** Industry standard to store salt with encrypted data

**Security still relies on:**
1. Strong master password (user responsibility)
2. PBKDF2 slow key derivation (100,000 iterations)
3. AES-256-GCM authenticated encryption
4. File permissions (0600 - owner only)

## Files Changed

### Modified Files (8)
1. `internal/models/credential.go` - Added VaultSalt field
2. `internal/storage/storage.go` - Store vault salt in config
3. `internal/cli/add.go` - Use VaultSalt instead of Salt
4. `internal/cli/list.go` - Use VaultSalt instead of Salt
5. `internal/cli/view.go` - Use VaultSalt instead of Salt
6. `internal/cli/search.go` - Use VaultSalt instead of Salt
7. `internal/cli/delete.go` - Use VaultSalt instead of Salt
8. `internal/cli/update.go` - Use VaultSalt instead of Salt

### New Files (2)
1. `test/crypto_test.go` - Unit tests for crypto functions
2. `BUGFIX.md` - This documentation

## Migration for Existing Users

**IMPORTANT:** If you already have an existing vault BEFORE this fix:

1. **Backup your vault:**
   ```bash
   cp -r ~/.passmanager ~/passmanager-backup
   ```

2. **You MUST re-initialize:**
   ```bash
   rm -rf ~/.passmanager
   ./passmanager init
   ```

3. **Re-add credentials manually:**
   - Old vault cannot be decrypted because vault salt was never stored
   - You'll need to manually add credentials again

**For new users:** No action needed, just use the application normally.

## Lessons Learned

1. **Salt Management Critical:** Proper salt storage is essential for encryption/decryption
2. **Test Early:** Unit tests would have caught this bug earlier
3. **Document Crypto Flow:** Clear documentation prevents confusion
4. **Config Versioning:** Consider adding config version for future migrations

## References

- PBKDF2 Key Derivation: https://en.wikipedia.org/wiki/PBKDF2
- AES-GCM Encryption: https://en.wikipedia.org/wiki/Galois/Counter_Mode
- Salt in Cryptography: https://en.wikipedia.org/wiki/Salt_(cryptography)

## Status

✅ **FIXED** - Decryption error resolved
✅ **TESTED** - Unit tests passing
✅ **DOCUMENTED** - Fix documented
✅ **READY** - Safe to use

---

**Fixed Date:** 2024-01-15
**Fix Version:** 1.0.1
**Bug Severity:** Critical
**Fix Complexity:** Low (one field addition + salt usage correction)
