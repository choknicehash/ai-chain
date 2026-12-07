
package chain

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"strings"
)

const DefaultChainID = "ai-chain-local-v1"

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
	if err := validateAccountAddress(t.From); err != nil {
		return fmt.Errorf("invalid transaction sender: %w", err)
	}
	if err := validateAccountAddress(t.To); err != nil {
		return fmt.Errorf("invalid transaction receiver: %w", err)
	}
	if t.From == t.To {
		return fmt.Errorf("sender and receiver must be different")
	}
	if t.Amount == 0 {
		return fmt.Errorf("transaction amount must be greater than zero")
	}
	return nil
}

func validateChainID(chainID string) error {
	if chainID == "" || chainID != strings.TrimSpace(chainID) {
		return fmt.Errorf("invalid chain ID")
	}
	if len(chainID) > 128 {
		return fmt.Errorf("chain ID is too long")
	}
	return nil
}

func (t Transaction) signingPayload(chainID string) ([]byte, error) {
	if err := validateChainID(chainID); err != nil {
		return nil, err
	}

	payload := struct {
		Domain  string `json:"domain"`
		ChainID string `json:"chain_id"`
		From    string `json:"from"`
		To      string `json:"to"`
		Amount  uint64 `json:"amount"`
		Nonce   uint64 `json:"nonce"`
	}{
		Domain:  "AI-CHAIN-TRANSACTION-V3",
		ChainID: chainID,
		From:    t.From,
		To:      t.To,
		Amount:  t.Amount,
		Nonce:   t.Nonce,
	}

	return json.Marshal(payload)
}

// Sign signs a transaction for the default local chain.
func (t *Transaction) Sign(keyPair *KeyPair) error {
	return t.SignForChain(keyPair, DefaultChainID)
}

// SignForChain signs a transaction for one specific chain.
func (t *Transaction) SignForChain(
	keyPair *KeyPair,
	chainID string,
) error {
	if t == nil {
		return fmt.Errorf("transaction is nil")
	}
	if keyPair == nil {
		return fmt.Errorf("key pair is nil")
	}
	if err := validateChainID(chainID); err != nil {
		return err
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

	payload, err := candidate.signingPayload(chainID)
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

// VerifyAuthorization checks a transaction for the default local chain.
func (t Transaction) VerifyAuthorization() error {
	return t.VerifyAuthorizationForChain(DefaultChainID)
}

// VerifyAuthorizationForChain checks authorization for a specific chain.
func (t Transaction) VerifyAuthorizationForChain(
	chainID string,
) error {
	if err := t.Validate(); err != nil {
		return err
	}
	if err := validateChainID(chainID); err != nil {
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

	payload, err := t.signingPayload(chainID)
	if err != nil {
		return err
	}

	if !VerifySignature(publicKey, payload, t.Signature) {
		return fmt.Errorf("invalid transaction signature")
	}

	return nil
}
