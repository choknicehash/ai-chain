
package chain

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/scrypt"
)

const (
	walletVersion = 1
	walletKDF     = "scrypt"
	walletN       = 1 << 15
	walletR       = 8
	walletP       = 1
	walletKeySize = 32
	walletSaltSize = 16
)

type encryptedWallet struct {
	Version    int    `json:"version"`
	KDF        string `json:"kdf"`
	Address    string `json:"address"`
	Salt       []byte `json:"salt"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
}

func walletAAD(address string) []byte {
	return []byte("AI-CHAIN-WALLET-V1|" + address)
}

func validateWalletPassword(password string) error {
	if len(password) < 12 {
		return fmt.Errorf("wallet password must be at least 12 bytes")
	}
	return nil
}

func validateKeyPair(keyPair *KeyPair) (string, error) {
	if keyPair == nil {
		return "", fmt.Errorf("key pair is nil")
	}
	if len(keyPair.PublicKey) != ed25519.PublicKeySize {
		return "", fmt.Errorf("invalid public key")
	}
	if len(keyPair.PrivateKey) != ed25519.PrivateKeySize {
		return "", fmt.Errorf("invalid private key")
	}

	derivedPublicKey := keyPair.PrivateKey.Public().(ed25519.PublicKey)
	if !bytes.Equal(derivedPublicKey, keyPair.PublicKey) {
		return "", fmt.Errorf("public and private keys do not match")
	}

	return AddressFromPublicKey(keyPair.PublicKey)
}

func SaveEncryptedWallet(
	filename string,
	keyPair *KeyPair,
	password string,
) error {
	if filename == "" {
		return fmt.Errorf("wallet filename is required")
	}
	if err := validateWalletPassword(password); err != nil {
		return err
	}

	address, err := validateKeyPair(keyPair)
	if err != nil {
		return err
	}

	salt := make([]byte, walletSaltSize)
	if _, err := rand.Read(salt); err != nil {
		return fmt.Errorf("generate wallet salt: %w", err)
	}

	nonce := make([]byte, 12)
	if _, err := rand.Read(nonce); err != nil {
		return fmt.Errorf("generate wallet nonce: %w", err)
	}

	encryptionKey, err := scrypt.Key(
		[]byte(password),
		salt,
		walletN,
		walletR,
		walletP,
		walletKeySize,
	)
	if err != nil {
		return fmt.Errorf("derive wallet key: %w", err)
	}
	defer clear(encryptionKey)

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return fmt.Errorf("create wallet cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("create wallet authenticator: %w", err)
	}

	ciphertext := gcm.Seal(
		nil,
		nonce,
		keyPair.PrivateKey,
		walletAAD(address),
	)

	wallet := encryptedWallet{
		Version:    walletVersion,
		KDF:        walletKDF,
		Address:    address,
		Salt:       salt,
		Nonce:      nonce,
		Ciphertext: ciphertext,
	}

	data, err := json.MarshalIndent(wallet, "", "  ")
	if err != nil {
		return fmt.Errorf("encode wallet: %w", err)
	}

	dir := filepath.Dir(filename)
	tempFile, err := os.CreateTemp(dir, ".aichain-wallet-*")
	if err != nil {
		return fmt.Errorf("create temporary wallet: %w", err)
	}

	tempName := tempFile.Name()
	defer os.Remove(tempName)

	if err := tempFile.Chmod(0600); err != nil {
		tempFile.Close()
		return fmt.Errorf("secure wallet permissions: %w", err)
	}

	if _, err := tempFile.Write(data); err != nil {
		tempFile.Close()
		return fmt.Errorf("write wallet: %w", err)
	}

	if err := tempFile.Sync(); err != nil {
		tempFile.Close()
		return fmt.Errorf("sync wallet: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("close wallet: %w", err)
	}

	if err := os.Rename(tempName, filename); err != nil {
		return fmt.Errorf("save wallet: %w", err)
	}

	return nil
}

func LoadEncryptedWallet(
	filename string,
	password string,
) (*KeyPair, error) {
	if err := validateWalletPassword(password); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read wallet: %w", err)
	}

	var wallet encryptedWallet
	if err := json.Unmarshal(data, &wallet); err != nil {
		return nil, fmt.Errorf("decode wallet: %w", err)
	}

	if wallet.Version != walletVersion {
		return nil, fmt.Errorf("unsupported wallet version")
	}
	if wallet.KDF != walletKDF {
		return nil, fmt.Errorf("unsupported wallet KDF")
	}
	if len(wallet.Salt) != walletSaltSize {
		return nil, fmt.Errorf("invalid wallet salt")
	}
	if len(wallet.Nonce) != 12 {
		return nil, fmt.Errorf("invalid wallet nonce")
	}
	if wallet.Address == "" || len(wallet.Ciphertext) == 0 {
		return nil, fmt.Errorf("invalid wallet data")
	}

	encryptionKey, err := scrypt.Key(
		[]byte(password),
		wallet.Salt,
		walletN,
		walletR,
		walletP,
		walletKeySize,
	)
	if err != nil {
		return nil, fmt.Errorf("derive wallet key: %w", err)
	}
	defer clear(encryptionKey)

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("create wallet cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create wallet authenticator: %w", err)
	}

	privateKeyBytes, err := gcm.Open(
		nil,
		wallet.Nonce,
		wallet.Ciphertext,
		walletAAD(wallet.Address),
	)
	if err != nil {
		return nil, fmt.Errorf("wallet decryption failed")
	}
	defer clear(privateKeyBytes)

	if len(privateKeyBytes) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid decrypted private key")
	}

	privateKey := ed25519.PrivateKey(
		append([]byte(nil), privateKeyBytes...),
	)
	publicKey := privateKey.Public().(ed25519.PublicKey)

	address, err := AddressFromPublicKey(publicKey)
	if err != nil {
		clear(privateKey)
		return nil, err
	}

	if address != wallet.Address {
		clear(privateKey)
		return nil, fmt.Errorf("wallet address verification failed")
	}

	return &KeyPair{
		PublicKey:  append(ed25519.PublicKey(nil), publicKey...),
		PrivateKey: privateKey,
	}, nil
}

