
package chain

import (
	"path/filepath"
	"testing"
)

func TestSaveAndLoadPreservesChainID(t *testing.T) {
	const mainnetID = "ai-chain-mainnet-v1"
	const testnetID = "ai-chain-testnet-v1"

	senderKey, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithChainID(
		mainnetID,
		map[string]uint64{sender: 100},
	)
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "chain.json")

	if err := c.SaveToFile(filename); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadFromFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.ChainID != mainnetID {
		t.Fatalf(
			"chain ID = %q, want %q",
			loaded.ChainID,
			mainnetID,
		)
	}

	wrongNetworkTx := Transaction{
		To:     receiver,
		Amount: 10,
		Nonce:  0,
	}

	if err := wrongNetworkTx.SignForChain(
		senderKey,
		testnetID,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := loaded.AddTransactionBlock(
		[]Transaction{wrongNetworkTx},
	); err == nil {
		t.Fatal("transaction from another chain was accepted")
	}

	if len(loaded.Blocks) != 1 {
		t.Fatal("chain changed after cross-chain transaction was rejected")
	}

	validTx := Transaction{
		To:     receiver,
		Amount: 10,
		Nonce:  0,
	}

	if err := validTx.SignForChain(
		senderKey,
		mainnetID,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := loaded.AddTransactionBlock(
		[]Transaction{validTx},
	); err != nil {
		t.Fatalf("valid transaction was rejected: %v", err)
	}

	if err := loaded.Validate(); err != nil {
		t.Fatal(err)
	}
}
