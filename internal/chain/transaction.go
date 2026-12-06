
package chain

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"strings"
)

type Transaction struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Amount    uint64 `json:"amount"`
	Nonce     uint64 `json:"nonce"`
	PublicKey []byte `json:"public_key,omitempty"`
	Signature []byte `json:"signature,omitempty"`
}

func (t Transaction) Validate() error {
	if strings.TrimSpace(t.From) == "" {
		return fmt.Errorf("transaction sender is required")
	}
	if strings.TrimSpace(t.To) == "" {
		return fmt.Errorf("transaction receiver is required")
	}
	if t.From != strings.TrimSpace(t.From) {
		return fmt.Errorf("transaction sender has surrounding whitespace")
	}
	if t.To != strings.TrimSpace(t.To) {
		return fmt.Errorf("transaction receiver has surrounding whitespace")
	}
	if t.From == t.To {
		return fmt.Errorf("sender and receiver must be different")
	}
	if t.Amount == 0 {
		return fmt.Errorf("transaction amount must be greater than zero")
	}
	return nil
}

func (t Transaction) signingPayload() ([]byte, error) {
	payload := struct {
		Domain string `json:"domain"`
		From   string `json:"from"`
		To     string `json:"to"`
		Amount uint64 `json:"amount"`
		Nonce  uint64 `json:"nonce"`
	}{
		Domain: "AI-CHAIN-TRANSACTION-V2",
		From:   t.From,
		To:     t.To,
		Amount: t.Amount,
		Nonce:  t.Nonce,
	}

	return json.Marshal(payload)
}

func (t *Transaction) Sign(keyPair *KeyPair) error {
	if t == nil {
		return fmt.Errorf("transaction is nil")
	}
	if keyPair == nil {
		return fmt.Errorf("key pair is nil")
	}

	address, err := AddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		return err
	}

	candidate := *t
	candidate.From = address
	candidate.PublicKey = append(
		ed25519.PublicKey(nil),
		keyPair.PublicKey...,
	)

	if err := candidate.Validate(); err != nil {
		return err
	}

	payload, err := candidate.signingPayload()
	if err != nil {
		return err
	}

	signature, err := keyPair.Sign(payload)
	if err != nil {
		return err
	}

	candidate.Signature = signature
	*t = candidate

	return nil
}

func (t Transaction) VerifyAuthorization() error {
	if err := t.Validate(); err != nil {
		return err
	}

	publicKey := ed25519.PublicKey(t.PublicKey)

	address, err := AddressFromPublicKey(publicKey)
	if err != nil {
		return err
	}

	if address != t.From {
		return fmt.Errorf("transaction sender does not match public key")
	}

	payload, err := t.signingPayload()
	if err != nil {
		return err
	}

	if !VerifySignature(publicKey, payload, t.Signature) {
		return fmt.Errorf("invalid transaction signature")
	}

	return nil
}
