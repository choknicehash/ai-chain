
package chain

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/crypto/scrypt"
)

const (
	walletVersion     = 1
	walletKDF         = "scrypt"
	walletN           = 1 << 15
	walletR           = 8
	walletP           = 1
	walletKeySize     = 32
	walletSaltSize    = 16
	walletNonceSize   = 12
	walletMaxFileSize = 16 * 1024
	walletGCMTagSize  = 16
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

// rejectDuplicateJSONKeys recursively rejects duplicate object keys.
func rejectDuplicateJSONKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var parseValue func() error

	parseValue = func() error {
		token, err := decoder.Token()
		if err != nil {
			return err
		}

		delim, isDelim := token.(json.Delim)
		if !isDelim {
			return nil
		}

		switch delim {
		case '{':
			seen := make(map[string]struct{})

			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return err
				}

				key, ok := keyToken.(string)
				if !ok {
					return fmt.Errorf("invalid JSON object key")
				}

				if _, exists := seen[key]; exists {
					return fmt.Errorf("duplicate JSON field: %s", key)
				}
				seen[key] = struct{}{}

				if err := parseValue(); err != nil {
					return err
				}
			}

			end, err := decoder.Token()
			if err != nil {
				return err
			}
			if end != json.Delim('}') {
				return fmt.Errorf("invalid JSON object ending")
			}

		case '[':
			for decoder.More() {
				if err := parseValue(); err != nil {
					return err
				}
			}

			end, err := decoder.Token()
			if err != nil {
				return err
			}
			if end != json.Delim(']') {
				return fmt.Errorf("invalid JSON array ending")
			}

		default:
			return fmt.Errorf("unexpected JSON delimiter")
		}

		return nil
	}

	if err := parseValue(); err != nil {
		return fmt.Errorf("invalid wallet JSON: %w", err)
	}

	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return fmt.Errorf("wallet contains trailing JSON data")
		}
		return fmt.Errorf("invalid trailing wallet data: %w", err)
	}

	return nil
}

// SaveEncryptedWallet saves an encrypted wallet and permits replacement.
func SaveEncryptedWallet(filename string, keyPair *KeyPair, password string) error {
	return saveEncryptedWallet(filename, keyPair, password, false)
}

// saveEncryptedWallet supports atomic no-replace creation when requested.
func saveEncryptedWallet(
	filename string,
	keyPair *KeyPair,
	password string,
	noReplace bool,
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

	nonce := make([]byte, walletNonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return fmt.Errorf("generate wallet nonce: %w", err)
	}

	passwordBytes := []byte(password)
	defer clear(passwordBytes)

	encryptionKey, err := scrypt.Key(
		passwordBytes,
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
	if len(data) > walletMaxFileSize {
		return fmt.Errorf("wallet file exceeds maximum size")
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
	if noReplace {
		if err := os.Link(tempName, filename); err != nil {
			if os.IsExist(err) {
				return fmt.Errorf("wallet file already exists")
			}
			return fmt.Errorf("install wallet without replacement: %w", err)
		}
		return syncWalletDirectory(dir)
	}

	if err := os.Rename(tempName, filename); err != nil {
		return fmt.Errorf("save wallet: %w", err)
	}
	return syncWalletDirectory(dir)
}

// LoadEncryptedWallet reads and decrypts a wallet file.
func LoadEncryptedWallet(filename, password string) (*KeyPair, error) {
	if filename == "" {
		return nil, fmt.Errorf("wallet filename is required")
	}
	if err := validateWalletPassword(password); err != nil {
		return nil, err
	}

	infoBefore, err := os.Lstat(filename)
	if err != nil {
		return nil, fmt.Errorf("inspect wallet file: %w", err)
	}
	if infoBefore.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("wallet file must not be a symbolic link")
	}
	if !infoBefore.Mode().IsRegular() {
		return nil, fmt.Errorf("wallet path must be a regular file")
	}
		if infoBefore.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("wallet file permissions are too permissive")
	}
	if infoBefore.Size() > walletMaxFileSize {
		return nil, fmt.Errorf("wallet file exceeds maximum size")
	}

	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open wallet: %w", err)
	}
	defer file.Close()

	infoAfter, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("inspect opened wallet: %w", err)
	}
	if !infoAfter.Mode().IsRegular() || !os.SameFile(infoBefore, infoAfter) {
		return nil, fmt.Errorf("wallet file changed during inspection")
	}	
	if infoAfter.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("wallet file permissions changed during inspection")
	}
	data, err := io.ReadAll(io.LimitReader(file, walletMaxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("read wallet: %w", err)
	}
	if len(data) > walletMaxFileSize {
		return nil, fmt.Errorf("wallet file exceeds maximum size")
	}

	if err := rejectDuplicateJSONKeys(data); err != nil {
		return nil, fmt.Errorf("wallet JSON validation failed: %w", err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var wallet encryptedWallet
	if err := decoder.Decode(&wallet); err != nil {
		return nil, fmt.Errorf("decode wallet: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("wallet contains trailing data")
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
	if len(wallet.Nonce) != walletNonceSize {
		return nil, fmt.Errorf("invalid wallet nonce")
	}
	if wallet.Address == "" {
		return nil, fmt.Errorf("invalid wallet address")
	}
	if len(wallet.Ciphertext) != ed25519.PrivateKeySize+walletGCMTagSize {
		return nil, fmt.Errorf("invalid wallet ciphertext size")
	}

	passwordBytes := []byte(password)
	defer clear(passwordBytes)

	encryptionKey, err := scrypt.Key(
		passwordBytes,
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
func syncWalletDirectory(dir string) error {
	directory, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("open wallet directory: %w", err)
	}
	defer directory.Close()

	if err := directory.Sync(); err != nil {
		return fmt.Errorf("sync wallet directory: %w", err)
	}

	return nil
}
