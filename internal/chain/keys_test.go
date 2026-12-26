
package chain

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestGenerateKeyPair(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	if len(keyPair.PublicKey) != ed25519.PublicKeySize {
		t.Fatal("invalid public key size")
	}

	if len(keyPair.PrivateKey) != ed25519.PrivateKeySize {
		t.Fatal("invalid private key size")
	}
}

func TestAddressFromPublicKey(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	address, err := AddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	if len(address) != 68 {
		t.Fatalf("unexpected address length: %d", len(address))
	}

	if address[:4] != "aic_" {
		t.Fatal("address must start with aic_")
	}
}

func TestSignAndVerifySignature(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain security test")

	signature, err := keyPair.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if !VerifySignature(keyPair.PublicKey, message, signature) {
		t.Fatal("valid signature was rejected")
	}

	if VerifySignature(keyPair.PublicKey, []byte("wrong message"), signature) {
		t.Fatal("invalid message was accepted")
	}
}

func TestSignatureCannotBeVerifiedWithAnotherKey(t *testing.T) {
	first, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	second, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain security test")

	signature, err := first.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if VerifySignature(second.PublicKey, message, signature) {
		t.Fatal("signature from another key was accepted")
	}
}

func TestSignRejectsInvalidPrivateKey(t *testing.T) {
	keyPair := &KeyPair{
		PrivateKey: []byte("invalid"),
	}

	_, err := keyPair.Sign([]byte("test"))
	if err == nil {
		t.Fatal("expected invalid private key to be rejected")
	}
}

func TestVerifySignatureRejectsInvalidInput(t *testing.T) {
	if VerifySignature(nil, []byte("test"), nil) {
		t.Fatal("invalid signature input was accepted")
	}

	if bytes.Equal(nil, []byte("unexpected")) {
		t.Fatal("unexpected byte comparison")
	}
}
func TestVerifySignatureRejectsWrongSignatureLength(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain security test")

	signature := make([]byte, ed25519.SignatureSize-1)

	if VerifySignature(keyPair.PublicKey, message, signature) {
		t.Fatal("signature with incorrect length should be rejected")
	}
}
func TestVerifySignatureRejectsWrongPublicKeyLength(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain security test")

	signature, err := keyPair.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	invalidPublicKey := ed25519.PublicKey([]byte("invalid"))

	if VerifySignature(invalidPublicKey, message, signature) {
		t.Fatal("public key with incorrect length should be rejected")
	}
}
func TestSignAndVerifyEmptyMessage(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	var message []byte

	signature, err := keyPair.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if !VerifySignature(keyPair.PublicKey, message, signature) {
		t.Fatal("valid signature for empty message was rejected")
	}
}
func TestAddressFromPublicKeyRejectsInvalidLength(t *testing.T) {
	invalidPublicKey := ed25519.PublicKey([]byte("invalid"))

	if _, err := AddressFromPublicKey(invalidPublicKey); err == nil {
		t.Fatal("invalid public key length should be rejected")
	}
}
func TestAddressFromPublicKeyRejectsNil(t *testing.T) {
	if _, err := AddressFromPublicKey(nil); err == nil {
		t.Fatal("nil public key should be rejected")
	}
}
func TestAddressFromPublicKeyIsDeterministic(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	first, err := AddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	second, err := AddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	if first != second {
		t.Fatal("same public key should produce the same address")
	}
}
func TestDifferentPublicKeysProduceDifferentAddresses(t *testing.T) {
	firstKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	secondKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	firstAddress, err := AddressFromPublicKey(firstKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	secondAddress, err := AddressFromPublicKey(secondKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	if firstAddress == secondAddress {
		t.Fatal("different public keys should produce different addresses")
	}
}
func TestAddressFromPublicKeyProducesValidHex(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	address, err := AddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	if len(address) <= 4 || address[:4] != "aic_" {
		t.Fatal("invalid address prefix")
	}

	decoded, err := hex.DecodeString(address[4:])
	if err != nil {
		t.Fatal("address must contain valid hexadecimal data")
	}

	if len(decoded) != 32 {
		t.Fatal("address hash must be 32 bytes")
	}
}
func TestAddressFromPublicKeyMatchesSHA256(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	address, err := AddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	expectedHash := sha256.Sum256(keyPair.PublicKey)
	expectedAddress := "aic_" + hex.EncodeToString(expectedHash[:])

	if address != expectedAddress {
		t.Fatal("address does not match SHA-256 public key hash")
	}
}
func TestGenerateKeyPairProducesUniqueKeys(t *testing.T) {
	first, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	second, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(first.PublicKey, second.PublicKey) {
		t.Fatal("generated public keys should be different")
	}

	if bytes.Equal(first.PrivateKey, second.PrivateKey) {
		t.Fatal("generated private keys should be different")
	}
}
func TestGenerateKeyPairPublicKeyMatchesPrivateKey(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	derivedPublicKey, ok := keyPair.PrivateKey.Public().(ed25519.PublicKey)
	if !ok {
		t.Fatal("could not derive public key from private key")
	}

	if !bytes.Equal(keyPair.PublicKey, derivedPublicKey) {
		t.Fatal("public key does not match private key")
	}
}
func TestSignRejectsNilKeyPair(t *testing.T) {
	var keyPair *KeyPair

	_, err := keyPair.Sign([]byte("AI Chain security test"))
	if err == nil {
		t.Fatal("nil key pair should be rejected")
	}
}
func TestSignRejectsNilPrivateKey(t *testing.T) {
	keyPair := &KeyPair{}

	_, err := keyPair.Sign([]byte("AI Chain security test"))
	if err == nil {
		t.Fatal("nil private key should be rejected")
	}
}
func TestSignRejectsShortPrivateKey(t *testing.T) {
	keyPair := &KeyPair{
		PrivateKey: make([]byte, ed25519.PrivateKeySize-1),
	}

	_, err := keyPair.Sign([]byte("AI Chain security test"))
	if err == nil {
		t.Fatal("short private key should be rejected")
	}
}
func TestSignRejectsLongPrivateKey(t *testing.T) {
	keyPair := &KeyPair{
		PrivateKey: make([]byte, ed25519.PrivateKeySize+1),
	}

	_, err := keyPair.Sign([]byte("AI Chain security test"))
	if err == nil {
		t.Fatal("long private key should be rejected")
	}
}
func TestSignProducesDifferentSignaturesForDifferentMessages(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	first, err := keyPair.Sign([]byte("message one"))
	if err != nil {
		t.Fatal(err)
	}

	second, err := keyPair.Sign([]byte("message two"))
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(first, second) {
		t.Fatal("different messages should produce different signatures")
	}
}
func TestSignIsDeterministic(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain deterministic signature")

	first, err := keyPair.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	second, err := keyPair.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(first, second) {
		t.Fatal("same key and message should produce the same signature")
	}
}
func TestVerifySignatureRejectsModifiedMessage(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	original := []byte("AI Chain original message")
	modified := []byte("AI Chain modified message")

	signature, err := keyPair.Sign(original)
	if err != nil {
		t.Fatal(err)
	}

	if VerifySignature(keyPair.PublicKey, modified, signature) {
		t.Fatal("signature should be rejected for modified message")
	}
}
func TestVerifySignatureRejectsDifferentPublicKey(t *testing.T) {
	alice, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	bob, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain ownership verification")

	signature, err := alice.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if VerifySignature(bob.PublicKey, message, signature) {
		t.Fatal("signature should not verify with another public key")
	}
}
func TestVerifySignatureRejectsTamperedSignature(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain signature integrity")

	signature, err := keyPair.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	signature[0] ^= 0xff

	if VerifySignature(keyPair.PublicKey, message, signature) {
		t.Fatal("tampered signature should be rejected")
	}
}
func TestVerifySignatureRejectsNilSignature(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain nil signature test")

	if VerifySignature(keyPair.PublicKey, message, nil) {
		t.Fatal("nil signature should be rejected")
	}
}
func TestVerifySignatureRejectsNilPublicKey(t *testing.T) {
	if VerifySignature(nil, []byte("AI Chain security test"), make([]byte, ed25519.SignatureSize)) {
		t.Fatal("nil public key should be rejected")
	}
}
func TestSignAndVerifyRepeatedly(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain repeated verification")

	for i := 0; i < 10; i++ {
		signature, err := keyPair.Sign(message)
		if err != nil {
			t.Fatal(err)
		}

		if !VerifySignature(keyPair.PublicKey, message, signature) {
			t.Fatalf("signature verification failed at iteration %d", i)
		}
	}
}
func TestGeneratedKeyPairsVerifyIndependently(t *testing.T) {
	first, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	second, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	firstMessage := []byte("first wallet message")
	secondMessage := []byte("second wallet message")

	firstSignature, err := first.Sign(firstMessage)
	if err != nil {
		t.Fatal(err)
	}

	secondSignature, err := second.Sign(secondMessage)
	if err != nil {
		t.Fatal(err)
	}

	if !VerifySignature(first.PublicKey, firstMessage, firstSignature) {
		t.Fatal("first key pair verification failed")
	}

	if !VerifySignature(second.PublicKey, secondMessage, secondSignature) {
		t.Fatal("second key pair verification failed")
	}

	if VerifySignature(first.PublicKey, secondMessage, secondSignature) {
		t.Fatal("second wallet signature should not verify with first public key")
	}
}
func TestVerifySignatureRejectsModifiedPublicKey(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain public key integrity")

	signature, err := keyPair.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	modifiedPublicKey := append(ed25519.PublicKey(nil), keyPair.PublicKey...)
	modifiedPublicKey[0] ^= 0xff

	if VerifySignature(modifiedPublicKey, message, signature) {
		t.Fatal("modified public key should be rejected")
	}
}
func TestVerifySignatureRejectsChangedEmptyMessage(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	signature, err := keyPair.Sign(nil)
	if err != nil {
		t.Fatal(err)
	}

	if VerifySignature(keyPair.PublicKey, []byte("changed"), signature) {
		t.Fatal("signature for empty message should reject changed message")
	}
}
func TestVerifySignatureRejectsRandomPublicKey(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain random public key test")

	signature, err := keyPair.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	randomPublicKey := make(ed25519.PublicKey, ed25519.PublicKeySize)

	if VerifySignature(randomPublicKey, message, signature) {
		t.Fatal("random public key should be rejected")
	}
}
func TestVerifySignatureRejectsDifferentMessageContent(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	original := []byte("AI Chain transaction amount 100")
	changed := []byte("AI Chain transaction amount 900")

	signature, err := keyPair.Sign(original)
	if err != nil {
		t.Fatal(err)
	}

	if VerifySignature(keyPair.PublicKey, changed, signature) {
		t.Fatal("signature should reject different transaction content")
	}
}
func TestVerifySignatureDoesNotModifyInputs(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain immutable verification")
	originalMessage := append([]byte(nil), message...)

	signature, err := keyPair.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	originalSignature := append([]byte(nil), signature...)
	originalPublicKey := append(ed25519.PublicKey(nil), keyPair.PublicKey...)

	if !VerifySignature(keyPair.PublicKey, message, signature) {
		t.Fatal("valid signature was rejected")
	}

	if !bytes.Equal(message, originalMessage) {
		t.Fatal("message was modified")
	}

	if !bytes.Equal(signature, originalSignature) {
		t.Fatal("signature was modified")
	}

	if !bytes.Equal(keyPair.PublicKey, originalPublicKey) {
		t.Fatal("public key was modified")
	}
}
func TestVerifySignatureRejectsCrossWalletReplay(t *testing.T) {
	alice, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	bob, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AI Chain wallet authorization")

	signature, err := alice.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if VerifySignature(bob.PublicKey, message, signature) {
		t.Fatal("Alice signature must not authenticate Bob")
	}
}
func TestVerifySignatureRejectsSingleByteMessageChange(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("AIC-100")
	signature, err := keyPair.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	modified := append([]byte(nil), message...)
	modified[0] ^= 1

	if VerifySignature(keyPair.PublicKey, modified, signature) {
		t.Fatal("signature should reject a one-byte message change")
	}
}
