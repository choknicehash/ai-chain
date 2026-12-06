
package chain

import "testing"

func TestNewChainUsesDefaultChainID(t *testing.T) {
	c := New()

	if c.ChainID != DefaultChainID {
		t.Fatalf(
			"chain ID = %q, want %q",
			c.ChainID,
			DefaultChainID,
		)
	}

	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestNewWithChainID(t *testing.T) {
	const chainID = "ai-chain-testnet-v1"

	c, err := NewWithChainID(chainID, nil)
	if err != nil {
		t.Fatal(err)
	}

	if c.ChainID != chainID {
		t.Fatalf("chain ID = %q, want %q", c.ChainID, chainID)
	}

	if c.Blocks[0].ChainID != chainID {
		t.Fatal("genesis block does not contain chain ID")
	}

	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestNewWithChainIDRejectsInvalidID(t *testing.T) {
	for _, chainID := range []string{
		"",
		" ai-chain ",
		"ai-chain\n",
	} {
		if _, err := NewWithChainID(chainID, nil); err == nil {
			t.Fatalf("expected invalid chain ID to be rejected: %q", chainID)
		}
	}
}

func TestTransactionSignatureIsBoundToChainID(t *testing.T) {
	key, _ := newTestWallet(t)
	_, receiver := newTestWallet(t)

	tx := Transaction{
		To:     receiver,
		Amount: 10,
		Nonce:  0,
	}

	if err := tx.SignForChain(key, "ai-chain-mainnet-v1"); err != nil {
		t.Fatal(err)
	}

	if err := tx.VerifyAuthorizationForChain(
		"ai-chain-mainnet-v1",
	); err != nil {
		t.Fatalf("correct chain rejected transaction: %v", err)
	}

	if err := tx.VerifyAuthorizationForChain(
		"ai-chain-testnet-v1",
	); err == nil {
		t.Fatal("transaction was accepted on another chain")
	}
}

func TestChainRejectsTransactionFromAnotherChain(t *testing.T) {
	key, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithChainID(
		"ai-chain-mainnet-v1",
		map[string]uint64{sender: 100},
	)
	if err != nil {
		t.Fatal(err)
	}

	tx := Transaction{
		To:     receiver,
		Amount: 10,
		Nonce:  0,
	}

	if err := tx.SignForChain(key, "ai-chain-testnet-v1"); err != nil {
		t.Fatal(err)
	}

	if _, err := c.AddTransactionBlock([]Transaction{tx}); err == nil {
		t.Fatal("transaction from another chain should be rejected")
	}

	if len(c.Blocks) != 1 {
		t.Fatal("chain changed after cross-chain transaction was rejected")
	}
}

func TestBlockHashIncludesChainID(t *testing.T) {
	c, err := NewWithChainID("ai-chain-mainnet-v1", nil)
	if err != nil {
		t.Fatal(err)
	}

	originalHash := c.Blocks[0].Hash

	modifiedBlock := c.Blocks[0]
	modifiedBlock.ChainID = "ai-chain-testnet-v1"

	if calculateHash(modifiedBlock) == originalHash {
		t.Fatal("block hash did not change after chain ID changed")
	}

	c.Blocks[0].ChainID = modifiedBlock.ChainID

	if err := c.Validate(); err == nil {
		t.Fatal("chain with changed genesis chain ID should be rejected")
	}
}

func TestBlocksUseChainID(t *testing.T) {
	c, err := NewWithChainID("ai-chain-testnet-v1", nil)
	if err != nil {
		t.Fatal(err)
	}

	block, err := c.AddBlock("test block")
	if err != nil {
		t.Fatal(err)
	}

	if block.ChainID != c.ChainID {
		t.Fatal("new block does not contain chain ID")
	}

	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
