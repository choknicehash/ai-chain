
package chain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"encoding/json"
	"bytes"
)

const testWalletPassword = "StrongWalletPassword2026!"

func createTestWallet(t *testing.T) (*KeyPair, string) {
	t.Helper()

	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "wallet.json")
	return keyPair, filename
}

func TestEncryptedWalletSaveAndLoad(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	)
	if err != nil {
		t.Fatal(err)
	}

	if string(loaded.PublicKey) != string(keyPair.PublicKey) {
		t.Fatal("loaded public key does not match")
	}

	if string(loaded.PrivateKey) != string(keyPair.PrivateKey) {
		t.Fatal("loaded private key does not match")
	}
}

func TestEncryptedWalletRejectsWrongPassword(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		"IncorrectWalletPassword2026!",
	); err == nil {
		t.Fatal("wallet accepted an incorrect password")
	}
}

func TestEncryptedWalletRejectsTampering(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	var wallet encryptedWallet
	if err := json.Unmarshal(data, &wallet); err != nil {
		t.Fatal(err)
	}

	if len(wallet.Ciphertext) == 0 {
		t.Fatal("wallet ciphertext is empty")
	}

	// Change the actual encrypted bytes, not Base64 padding bits.
	wallet.Ciphertext[0] ^= 0x01

	tamperedData, err := json.Marshal(wallet)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filename, tamperedData, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("tampered wallet was accepted")
	}
}
func TestEncryptedWalletUsesRestrictedPermissions(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	if info.Mode().Perm() != 0600 {
		t.Fatalf(
			"wallet permissions = %o, want 600",
			info.Mode().Perm(),
		)
	}
}

func TestEncryptedWalletRejectsOversizedFile(t *testing.T) {
	_, filename := createTestWallet(t)

	data := strings.Repeat("A", walletMaxFileSize+1)
	if err := os.WriteFile(filename, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("oversized wallet file was accepted")
	}
}

func TestEncryptedWalletRejectsUnknownJSONField(t *testing.T) {
	_, filename := createTestWallet(t)

	data := `{
		"version": 1,
		"kdf": "scrypt",
		"address": "aic_test",
		"salt": "AAAAAAAAAAAAAAAAAAAAAA==",
		"nonce": "AAAAAAAAAAAAAAAA",
		"ciphertext": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"unexpected": true
	}`

	if err := os.WriteFile(filename, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with unknown JSON field was accepted")
	}
}

func TestEncryptedWalletRejectsTrailingJSON(t *testing.T) {
	_, filename := createTestWallet(t)

	data := `{} {}`

	if err := os.WriteFile(filename, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with trailing JSON was accepted")
	}
}

func TestEncryptedWalletRejectsMismatchedKeyPair(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	otherKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	keyPair.PublicKey = otherKeyPair.PublicKey

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet accepted mismatched public and private keys")
	}
}

func TestEncryptedWalletRejectsEmptyFilename(t *testing.T) {
	keyPair, _ := createTestWallet(t)

	if err := SaveEncryptedWallet(
		"",
		keyPair,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet accepted empty filename")
	}

	if _, err := LoadEncryptedWallet(
		"",
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet loader accepted empty filename")
	}
}
func TestEncryptedWalletRejectsDuplicateJSONKeys(t *testing.T) {
	_, filename := createTestWallet(t)

	data := `{"version":1,"version":1}`

	if err := os.WriteFile(filename, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with duplicate JSON keys was accepted")
	}
}

func TestEncryptedWalletRejectsSymbolicLink(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	linkName := filepath.Join(t.TempDir(), "wallet-link.json")

	if err := os.Symlink(filename, linkName); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		linkName,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet loader accepted a symbolic link")
	}
}
func TestSaveEncryptedWalletDoesNotFollowSymbolicLink(t *testing.T) {
	keyPair, target := createTestWallet(t)

	originalData := []byte("original target data")
	if err := os.WriteFile(target, originalData, 0600); err != nil {
		t.Fatal(err)
	}

	linkName := filepath.Join(t.TempDir(), "wallet-link.json")
	if err := os.Symlink(target, linkName); err != nil {
		t.Skipf("symbolic links are not supported: %v", err)
	}

	if err := SaveEncryptedWallet(linkName, keyPair, testWalletPassword); err != nil {
		t.Fatal(err)
	}

	after, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(after, originalData) {
		t.Fatal("original symbolic link target was modified")
	}

	info, err := os.Lstat(linkName)
	if err != nil {
		t.Fatal(err)
	}

	if !info.Mode().IsRegular() {
		t.Fatal("wallet path should be a regular file after saving")
	}

	if _, err := LoadEncryptedWallet(linkName, testWalletPassword); err != nil {
		t.Fatalf("saved wallet could not be loaded: %v", err)
	}
}
func TestEncryptedWalletRejectsDirectory(t *testing.T) {
	dir := t.TempDir()

	if _, err := LoadEncryptedWallet(
		dir,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet loader accepted a directory")
	}
}
func TestSaveEncryptedWalletRejectsMissingDirectory(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	missingFilename := filepath.Join(
		filepath.Dir(filename),
		"missing",
		"wallet.json",
	)

	err := SaveEncryptedWallet(
		missingFilename,
		keyPair,
		testWalletPassword,
	)
	if err == nil {
		t.Fatal("saving wallet to a missing directory should fail")
	}

	if _, err := os.Stat(missingFilename); !os.IsNotExist(err) {
		t.Fatal("wallet file should not exist")
	}
}
func TestEncryptedWalletRejectsMalformedJSON(t *testing.T) {
	_, filename := createTestWallet(t)

	data := `{"version":1,"kdf":"scrypt"`

	if err := os.WriteFile(filename, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with malformed JSON was accepted")
	}
}
func TestEncryptedWalletRejectsModifiedAddress(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	var wallet encryptedWallet
	if err := json.Unmarshal(data, &wallet); err != nil {
		t.Fatal(err)
	}

	wallet.Address = wallet.Address + "x"

	modifiedData, err := json.Marshal(wallet)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filename, modifiedData, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with modified address was accepted")
	}
}
func TestEncryptedWalletRejectsUnsupportedVersion(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	var wallet encryptedWallet
	if err := json.Unmarshal(data, &wallet); err != nil {
		t.Fatal(err)
	}

	wallet.Version = walletVersion + 1

	modifiedData, err := json.Marshal(wallet)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filename, modifiedData, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with unsupported version was accepted")
	}
}

func TestEncryptedWalletRejectsUnsupportedKDF(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	var wallet encryptedWallet
	if err := json.Unmarshal(data, &wallet); err != nil {
		t.Fatal(err)
	}

	wallet.KDF = "unsupported-kdf"

	modifiedData, err := json.Marshal(wallet)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filename, modifiedData, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with unsupported KDF was accepted")
	}
}

func TestEncryptedWalletRejectsMalformedSalt(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	var wallet encryptedWallet
	if err := json.Unmarshal(data, &wallet); err != nil {
		t.Fatal(err)
	}

	wallet.Salt = []byte("bad-salt")

	modifiedData, err := json.Marshal(wallet)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filename, modifiedData, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with malformed salt was accepted")
	}
}

func TestEncryptedWalletRejectsEmptySalt(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	var wallet encryptedWallet
	if err := json.Unmarshal(data, &wallet); err != nil {
		t.Fatal(err)
	}

	wallet.Salt = []byte{}

	modifiedData, err := json.Marshal(wallet)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filename, modifiedData, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with empty salt was accepted")
	}
}
func TestEncryptedWalletRejectsMalformedNonce(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	var wallet encryptedWallet
	if err := json.Unmarshal(data, &wallet); err != nil {
		t.Fatal(err)
	}

	wallet.Nonce = []byte("bad-nonce")

	modifiedData, err := json.Marshal(wallet)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filename, modifiedData, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with malformed nonce was accepted")
	}
}
func TestEncryptedWalletRejectsEmptyCiphertext(t *testing.T) {
    keyPair, filename := createTestWallet(t)

    if err := SaveEncryptedWallet(
        filename,
        keyPair,
        testWalletPassword,
    ); err != nil {
        t.Fatal(err)
    }

    data, err := os.ReadFile(filename)
    if err != nil {
        t.Fatal(err)
    }

    var wallet encryptedWallet
    if err := json.Unmarshal(data, &wallet); err != nil {
        t.Fatal(err)
    }

    wallet.Ciphertext = []byte{}

    modifiedData, err := json.Marshal(wallet)
    if err != nil {
        t.Fatal(err)
    }

    if err := os.WriteFile(filename, modifiedData, 0600); err != nil {
        t.Fatal(err)
    }

    if _, err := LoadEncryptedWallet(
        filename,
        testWalletPassword,
    ); err == nil {
        t.Fatal("wallet with empty ciphertext was accepted")
    }
}
func TestEncryptedWalletRejectsMalformedCiphertext(t *testing.T) {
    keyPair, filename := createTestWallet(t)

    if err := SaveEncryptedWallet(
        filename,
        keyPair,
        testWalletPassword,
    ); err != nil {
        t.Fatal(err)
    }

    data, err := os.ReadFile(filename)
    if err != nil {
        t.Fatal(err)
    }

    var wallet encryptedWallet
    if err := json.Unmarshal(data, &wallet); err != nil {
        t.Fatal(err)
    }

    wallet.Ciphertext = []byte("invalid-ciphertext")

    modifiedData, err := json.Marshal(wallet)
    if err != nil {
        t.Fatal(err)
    }

    if err := os.WriteFile(filename, modifiedData, 0600); err != nil {
        t.Fatal(err)
    }

    if _, err := LoadEncryptedWallet(
        filename,
        testWalletPassword,
    ); err == nil {
        t.Fatal("wallet with malformed ciphertext was accepted")
    }
}
func TestEncryptedWalletRejectsShortCiphertext(t *testing.T) {
    keyPair, filename := createTestWallet(t)

    if err := SaveEncryptedWallet(
        filename,
        keyPair,
        testWalletPassword,
    ); err != nil {
        t.Fatal(err)
    }

    data, err := os.ReadFile(filename)
    if err != nil {
        t.Fatal(err)
    }

    var wallet encryptedWallet
    if err := json.Unmarshal(data, &wallet); err != nil {
        t.Fatal(err)
    }

    wallet.Ciphertext = []byte("short")

    modifiedData, err := json.Marshal(wallet)
    if err != nil {
        t.Fatal(err)
    }

    if err := os.WriteFile(filename, modifiedData, 0600); err != nil {
        t.Fatal(err)
    }

    if _, err := LoadEncryptedWallet(
        filename,
        testWalletPassword,
    ); err == nil {
        t.Fatal("wallet with short ciphertext was accepted")
    }
}
func TestLoadEncryptedWalletRejectsWrongPassword(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "wallet.json")

	if err := SaveEncryptedWallet(filename, keyPair, "correct-password-123"); err != nil {
		t.Fatal(err)
	}

	_, err = LoadEncryptedWallet(filename, "wrong-password-123")
	if err == nil {
		t.Fatal("wallet should reject an incorrect password")
	}
}
func TestSaveEncryptedWalletRejectsShortPassword(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "wallet.json")

	err = SaveEncryptedWallet(filename, keyPair, "short")
	if err == nil {
		t.Fatal("short password should be rejected")
	}

	if _, err := os.Stat(filename); !os.IsNotExist(err) {
		t.Fatal("wallet file should not be created")
	}
}
func TestLoadEncryptedWalletRejectsShortPassword(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "wallet.json")

	if err := SaveEncryptedWallet(filename, keyPair, "correct-password-123"); err != nil {
		t.Fatal(err)
	}

	_, err = LoadEncryptedWallet(filename, "short")
	if err == nil {
		t.Fatal("short password should be rejected")
	}
}
func TestSaveEncryptedWalletPreservesExistingFileOnValidationFailure(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(filename, keyPair, testWalletPassword); err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	if err := SaveEncryptedWallet(filename, keyPair, "short"); err == nil {
		t.Fatal("saving with a short password should fail")
	}

	after, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Fatal("existing wallet file changed after failed save")
	}
}
func TestSaveEncryptedWalletPreservesExistingFileOnInvalidKeyPair(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(filename, keyPair, testWalletPassword); err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	invalidKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	invalidKeyPair.PublicKey = append(
		[]byte(nil),
		keyPair.PublicKey...,
	)

	if err := SaveEncryptedWallet(
		filename,
		invalidKeyPair,
		testWalletPassword,
	); err == nil {
		t.Fatal("saving an invalid key pair should fail")
	}

	after, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Fatal("existing wallet changed after invalid key pair")
	}
}
func TestSaveEncryptedWalletWithoutReplacement(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := saveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
		true,
	); err != nil {
		t.Fatal(err)
	}

	otherKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	err = saveEncryptedWallet(
		filename,
		otherKeyPair,
		testWalletPassword,
		true,
	)
	if err == nil {
		t.Fatal("existing wallet should not be replaced")
	}

	loaded, err := LoadEncryptedWallet(filename, testWalletPassword)
	if err != nil {
		t.Fatal(err)
	}

	if string(loaded.PublicKey) != string(keyPair.PublicKey) {
		t.Fatal("original wallet was unexpectedly replaced")
	}
}
func TestSaveEncryptedWalletCleansUpTemporaryFileOnFailure(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := os.Mkdir(filename, 0700); err != nil {
		t.Fatal(err)
	}

	err := SaveEncryptedWallet(filename, keyPair, testWalletPassword)
	if err == nil {
		t.Fatal("saving over a directory should fail")
	}

	entries, err := os.ReadDir(filepath.Dir(filename))
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".aichain-wallet-") {
			t.Fatalf("temporary wallet file was not cleaned up: %s", entry.Name())
		}
	}
}
func TestSaveEncryptedWalletReplacesExistingWallet(t *testing.T) {
	firstKeyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(filename, firstKeyPair, testWalletPassword); err != nil {
		t.Fatal(err)
	}

	secondKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	if err := SaveEncryptedWallet(filename, secondKeyPair, testWalletPassword); err != nil {
		t.Fatal(err)
	}
info, err := os.Stat(filename)
if err != nil {
	t.Fatal(err)
}

if info.Mode().Perm() != 0600 {
	t.Fatalf("replaced wallet permissions = %o, want 600", info.Mode().Perm())
}
	loaded, err := LoadEncryptedWallet(filename, testWalletPassword)
	if err != nil {
		t.Fatal(err)
	}

	if string(loaded.PublicKey) != string(secondKeyPair.PublicKey) {
		t.Fatal("wallet was not replaced with the new key pair")
	}
}
func TestLoadEncryptedWalletRejectsInsecurePermissions(t *testing.T) {
	keyPair, filename := createTestWallet(t)

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		testWalletPassword,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(filename, 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		testWalletPassword,
	); err == nil {
		t.Fatal("wallet with insecure permissions was accepted")
	}
}
