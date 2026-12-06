
package chain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptedWalletSaveAndLoad(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "wallet.json")
	password := "StrongWalletPassword2026!"

	if err := SaveEncryptedWallet(filename, keyPair, password); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadEncryptedWallet(filename, password)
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
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "wallet.json")

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		"CorrectPassword2026!",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		"IncorrectPassword2026!",
	); err == nil {
		t.Fatal("wallet accepted an incorrect password")
	}
}

func TestEncryptedWalletRejectsTampering(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "wallet.json")

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		"StrongWalletPassword2026!",
	); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	data[len(data)-5] ^= 1

	if err := os.WriteFile(filename, data, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadEncryptedWallet(
		filename,
		"StrongWalletPassword2026!",
	); err == nil {
		t.Fatal("tampered wallet was accepted")
	}
}

func TestEncryptedWalletRejectsShortPassword(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "wallet.json")

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		"short",
	); err == nil {
		t.Fatal("short password was accepted")
	}
}

func TestEncryptedWalletUsesRestrictedPermissions(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "wallet.json")

	if err := SaveEncryptedWallet(
		filename,
		keyPair,
		"StrongWalletPassword2026!",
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

