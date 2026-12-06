
package chain

import (
	"fmt"
	"os"
)

// CreateEncryptedWallet generates a new key pair and saves it encrypted.
// It refuses to create a wallet at a path that already exists.
func CreateEncryptedWallet(filename, password string) (string, error) {
	if filename == "" {
		return "", fmt.Errorf("wallet filename is required")
	}

	if _, err := os.Lstat(filename); err == nil {
		return "", fmt.Errorf("wallet file already exists")
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("check wallet path: %w", err)
	}

	keyPair, err := GenerateKeyPair()
	if err != nil {
		return "", err
	}
	defer clear(keyPair.PrivateKey)

	address, err := AddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		return "", err
	}

	if err := SaveEncryptedWallet(filename, keyPair, password); err != nil {
		return "", err
	}

	return address, nil
}

// SignTransactionWithWallet decrypts a wallet, signs one transaction
// for the specified chain, and clears the private key from memory afterward.
func SignTransactionWithWallet(
	filename string,
	password string,
	tx *Transaction,
	chainID string,
) error {
	if tx == nil {
		return fmt.Errorf("transaction is nil")
	}

	keyPair, err := LoadEncryptedWallet(filename, password)
	if err != nil {
		return fmt.Errorf("load signing wallet: %w", err)
	}
	defer clear(keyPair.PrivateKey)

	if err := tx.SignForChain(keyPair, chainID); err != nil {
		return fmt.Errorf("sign transaction: %w", err)
	}

	return nil
}

// SignTransactionWithDefaultWallet signs for the default local chain.
func SignTransactionWithDefaultWallet(
	filename string,
	password string,
	tx *Transaction,
) error {
	return SignTransactionWithWallet(
		filename,
		password,
		tx,
		DefaultChainID,
	)
}
