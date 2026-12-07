
package chain

import (
	"path/filepath"
	"sync"
	"testing"
)

const accountTestPassword = "StrongAccountPassword2026!"

func TestCreateEncryptedWallet(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "account.json")

	address, err := CreateEncryptedWallet(filename, accountTestPassword)
	if err != nil {
		t.Fatal(err)
	}

	if address == "" {
		t.Fatal("wallet address is empty")
	}

	keyPair, err := LoadEncryptedWallet(filename, accountTestPassword)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(keyPair.PrivateKey)

	loadedAddress, err := AddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	if loadedAddress != address {
		t.Fatal("loaded wallet address does not match")
	}
}

func TestCreateEncryptedWalletRejectsExistingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "account.json")

	if _, err := CreateEncryptedWallet(filename, accountTestPassword); err != nil {
		t.Fatal(err)
	}

	if _, err := CreateEncryptedWallet(filename, accountTestPassword); err == nil {
		t.Fatal("wallet creation overwrote an existing file")
	}
}

func TestSignTransactionWithWallet(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "account.json")

	address, err := CreateEncryptedWallet(filename, accountTestPassword)
	if err != nil {
		t.Fatal(err)
	}

	_, recipientAddress := newTestWallet(t)

tx := &Transaction{
    To:     recipientAddress,
    Amount: 100,
    Nonce:  0,
}

	if err := SignTransactionWithWallet(
		filename,
		accountTestPassword,
		tx,
		DefaultChainID,
	); err != nil {
		t.Fatal(err)
	}

	if tx.From != address {
		t.Fatal("transaction sender does not match wallet address")
	}

	if err := tx.VerifyAuthorizationForChain(DefaultChainID); err != nil {
		t.Fatalf("signed transaction authorization failed: %v", err)
	}
}

func TestSignTransactionWithWalletRejectsWrongPassword(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "account.json")

	if _, err := CreateEncryptedWallet(filename, accountTestPassword); err != nil {
		t.Fatal(err)
	}

	tx := &Transaction{
		To:     "aic_receiver",
		Amount: 100,
	}

	if err := SignTransactionWithWallet(
		filename,
		"WrongAccountPassword2026!",
		tx,
		DefaultChainID,
	); err == nil {
		t.Fatal("wallet accepted an incorrect password")
	}

	if len(tx.Signature) != 0 {
		t.Fatal("transaction was signed with an incorrect password")
	}
}

func TestSignTransactionWithWalletRejectsWrongChainID(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "account.json")

	if _, err := CreateEncryptedWallet(filename, accountTestPassword); err != nil {
		t.Fatal(err)
	}

	_, recipientAddress := newTestWallet(t)

tx := &Transaction{
    To:     recipientAddress,
    Amount: 100,
}

	if err := SignTransactionWithWallet(
		filename,
		accountTestPassword,
		tx,
		"wrong-chain-id",
	); err != nil {
		t.Fatal(err)
	}

	if err := tx.VerifyAuthorizationForChain(DefaultChainID); err == nil {
		t.Fatal("transaction was accepted on a different chain")
	}
}

func TestSignTransactionWithWalletRejectsNilTransaction(t *testing.T) {
	err := SignTransactionWithWallet(
		"unused.json",
		accountTestPassword,
		nil,
		DefaultChainID,
	)

	if err == nil {
		t.Fatal("nil transaction was accepted")
	}
}

func TestCreateEncryptedWalletConcurrentNoReplace(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "concurrent-wallet.json")

	const workers = 4

	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			_, err := CreateEncryptedWallet(
				filename,
				accountTestPassword,
			)
			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if successCount != 1 {
		t.Fatalf(
			"expected exactly one successful creation, got %d",
			successCount,
		)
	}

	keyPair, err := LoadEncryptedWallet(
		filename,
		accountTestPassword,
	)
	if err != nil {
		t.Fatalf("wallet file is invalid: %v", err)
	}
	defer clear(keyPair.PrivateKey)
}
