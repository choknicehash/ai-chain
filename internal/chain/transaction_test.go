
package chain

import (
	"strings"
	"testing"
)

func TestTransactionValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Transaction, string, string)
		wantErr bool
	}{
		{name: "valid transaction"},
		{
			name: "missing sender",
			mutate: func(tx *Transaction, _, _ string) {
				tx.From = ""
			},
			wantErr: true,
		},
		{
			name: "missing receiver",
			mutate: func(tx *Transaction, _, _ string) {
				tx.To = ""
			},
			wantErr: true,
		},
		{
			name: "same sender and receiver",
			mutate: func(tx *Transaction, from, _ string) {
				tx.To = from
			},
			wantErr: true,
		},
		{
			name: "sender has surrounding whitespace",
			mutate: func(tx *Transaction, _, _ string) {
				tx.From = " " + tx.From
			},
			wantErr: true,
		},
		{
			name: "receiver has surrounding whitespace",
			mutate: func(tx *Transaction, _, _ string) {
				tx.To = " " + tx.To
			},
			wantErr: true,
		},
		{
			name: "malformed receiver",
			mutate: func(tx *Transaction, _, _ string) {
				tx.To = "not-an-address"
			},
			wantErr: true,
		},
		{
			name: "zero amount",
			mutate: func(tx *Transaction, _, _ string) {
				tx.Amount = 0
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, from := newTestWallet(t)
			_, to := newTestWallet(t)

			tx := Transaction{
				From:   from,
				To:     to,
				Amount: 100,
			}

			if test.mutate != nil {
				test.mutate(&tx, from, to)
			}

			err := tx.Validate()

			if test.wantErr && err == nil {
				t.Fatal("expected validation error")
			}

			if !test.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}

func createSignedTestTransaction(t *testing.T) (Transaction, *KeyPair) {
	t.Helper()

	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	_, recipient := newTestWallet(t)

	tx := Transaction{
		To:     recipient,
		Amount: 100,
	}

	if err := tx.Sign(keyPair); err != nil {
		t.Fatal(err)
	}

	return tx, keyPair
}

func TestTransactionSignDerivesSenderAddress(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	_, recipient := newTestWallet(t)

	tx := Transaction{
		To:     recipient,
		Amount: 100,
	}

	if err := tx.Sign(keyPair); err != nil {
		t.Fatal(err)
	}

	expectedAddress, err := AddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	if tx.From != expectedAddress {
		t.Fatalf(
			"unexpected sender address: got %q, want %q",
			tx.From,
			expectedAddress,
		)
	}
}

func TestTransactionVerifyAuthorization(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	if err := tx.VerifyAuthorization(); err != nil {
		t.Fatalf("valid transaction authorization was rejected: %v", err)
	}
}

func TestTransactionRejectsTamperedReceiver(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)
	_, anotherReceiver := newTestWallet(t)

	tx.To = anotherReceiver

	if err := tx.VerifyAuthorization(); err == nil {
		t.Fatal("transaction with tampered receiver was accepted")
	}
}

func TestTransactionRejectsMalformedReceiver(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	tx.To = "not-an-address"

	if err := tx.VerifyAuthorization(); err == nil {
		t.Fatal("transaction with malformed receiver was accepted")
	}
}

func TestTransactionRejectsTamperedAmount(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	tx.Amount++

	if err := tx.VerifyAuthorization(); err == nil {
		t.Fatal("transaction with tampered amount was accepted")
	}
}

func TestTransactionRejectsTamperedSender(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	tx.From = "aic_fake_address"

	if err := tx.VerifyAuthorization(); err == nil {
		t.Fatal("transaction with tampered sender was accepted")
	}
}

func TestTransactionRejectsAnotherPublicKey(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	anotherKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	tx.PublicKey = anotherKeyPair.PublicKey

	if err := tx.VerifyAuthorization(); err == nil {
		t.Fatal("transaction with another public key was accepted")
	}
}

func TestTransactionRejectsInvalidSignature(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	tx.Signature[0] ^= 0xff

	if err := tx.VerifyAuthorization(); err == nil {
		t.Fatal("transaction with invalid signature was accepted")
	}
}

func TestTransactionSignDoesNotMutateOnFailure(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	tx := Transaction{
		To:     "",
		Amount: 100,
	}

	original := tx

	if err := tx.Sign(keyPair); err == nil {
		t.Fatal("expected signing to fail")
	}

	if tx.From != original.From ||
		tx.To != original.To ||
		tx.Amount != original.Amount ||
		len(tx.PublicKey) != 0 ||
		len(tx.Signature) != 0 {
		t.Fatal("transaction was modified after signing failed")
	}
}

func TestTransactionRejectsModifiedSignature(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	originalSignature := append([]byte(nil), tx.Signature...)

	tx.Signature = make([]byte, len(originalSignature))
	copy(tx.Signature, originalSignature)

	tx.Signature[0] ^= 0xff

	if err := tx.VerifyAuthorization(); err == nil {
		t.Fatal("modified signature should be rejected")
	}
}

func TestTransactionRejectsSpoofedSender(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	anotherKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	anotherAddress, err := AddressFromPublicKey(anotherKeyPair.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	tx.From = anotherAddress

	if err := tx.VerifyAuthorization(); err == nil {
		t.Fatal("spoofed sender should be rejected")
	}
}
func TestTransactionRejectsMalformedSender(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	tx.From = "not-an-address"

	if err := tx.VerifyAuthorization(); err == nil {
		t.Fatal("transaction with malformed sender was accepted")
	}
}
func TestTransactionRejectsInvalidChainID(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	if err := tx.VerifyAuthorizationForChain(" invalid-chain "); err == nil {
		t.Fatal("transaction with invalid chain ID should be rejected")
	}
}
func TestTransactionRejectsTooLongChainID(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	chainID := strings.Repeat("a", 129)

	if err := tx.VerifyAuthorizationForChain(chainID); err == nil {
		t.Fatal("transaction with too long chain ID should be rejected")
	}
}
func TestTransactionRejectsEmptyChainID(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	if err := tx.VerifyAuthorizationForChain(""); err == nil {
		t.Fatal("transaction with empty chain ID should be rejected")
	}
}
func TestTransactionRejectsWhitespaceChainID(t *testing.T) {
	tx, _ := createSignedTestTransaction(t)

	if err := tx.VerifyAuthorizationForChain("   "); err == nil {
		t.Fatal("transaction with whitespace chain ID should be rejected")
	}
}
func TestTransactionRejectsWrongChainID(t *testing.T) {
	tx, keyPair := createSignedTestTransaction(t)

	if err := tx.SignForChain(keyPair, "ai-chain-test-v1"); err != nil {
		t.Fatal(err)
	}

	if err := tx.VerifyAuthorizationForChain("ai-chain-main-v1"); err == nil {
		t.Fatal("transaction signed for another chain should be rejected")
	}
}
func TestTransactionRejectsSelfTransferWhenSigning(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	sender, err := AddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	tx := Transaction{
		To:     sender,
		Amount: 100,
	}

	if err := tx.Sign(keyPair); err == nil {
		t.Fatal("self-transfer should be rejected")
	}

	if tx.From != "" || len(tx.Signature) != 0 {
		t.Fatal("transaction changed after self-transfer was rejected")
	}
}
func TestTransactionRejectsNilKeyPair(t *testing.T) {
	_, recipient := newTestWallet(t)

	tx := Transaction{
		To:     recipient,
		Amount: 100,
	}

	if err := tx.Sign(nil); err == nil {
		t.Fatal("nil key pair should be rejected")
	}

	if tx.From != "" || len(tx.PublicKey) != 0 || len(tx.Signature) != 0 {
		t.Fatal("transaction changed after nil key pair was rejected")
	}
}
func TestTransactionRejectsNilTransactionWhenSigning(t *testing.T) {
	var tx *Transaction

	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	if err := tx.Sign(keyPair); err == nil {
		t.Fatal("nil transaction should be rejected")
	}
}
func TestTransactionRejectsInvalidPublicKeyWhenSigning(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	_, recipient := newTestWallet(t)

	keyPair.PublicKey = []byte("invalid-public-key")

	tx := Transaction{
		To:     recipient,
		Amount: 100,
	}

	if err := tx.Sign(keyPair); err == nil {
		t.Fatal("invalid public key should be rejected")
	}

	if tx.From != "" || len(tx.Signature) != 0 {
		t.Fatal("transaction changed after invalid public key was rejected")
	}
}
