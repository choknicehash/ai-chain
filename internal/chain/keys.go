
package chain

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type KeyPair struct {
	PublicKey  ed25519.PublicKey
	PrivateKey ed25519.PrivateKey
}

func GenerateKeyPair() (*KeyPair, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate key pair: %w", err)
	}

	return &KeyPair{
		PublicKey:  publicKey,
		PrivateKey: privateKey,
	}, nil
}

func AddressFromPublicKey(publicKey ed25519.PublicKey) (string, error) {
	if len(publicKey) != ed25519.PublicKeySize {
		return "", fmt.Errorf("invalid public key size")
	}

	hash := sha256.Sum256(publicKey)

	return "aic_" + hex.EncodeToString(hash[:]), nil
}

func (k *KeyPair) Sign(message []byte) ([]byte, error) {
	if k == nil || len(k.PrivateKey) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid private key")
	}

	return ed25519.Sign(k.PrivateKey, message), nil
}

func VerifySignature(
	publicKey ed25519.PublicKey,
	message []byte,
	signature []byte,
) bool {
	if len(publicKey) != ed25519.PublicKeySize {
		return false
	}

	if len(signature) != ed25519.SignatureSize {
		return false
	}

	return ed25519.Verify(publicKey, message, signature)
}
