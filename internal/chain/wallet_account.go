
package chain

import (
	"fmt"
)

// CreateEncryptedWallet generates a new key pair and saves it encrypted.
// It atomically refuses to replace an existing wallet file.
func CreateEncryptedWallet(filename, password string) (string, error) {
	if filename == "" {
		return "", fmt.Errorf("wallet filename is required")
	}

	if err := validateWalletPassword(password); err != nil {
		return "", err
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

	if err := saveEncryptedWallet(filename, keyPair, password, true); err != nil {
		return "", err
	}

	return address, nil
}

// SignTransactionWithWallet decrypts a wallet, signs one transaction,
// and clears the private key from memory afterward.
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
