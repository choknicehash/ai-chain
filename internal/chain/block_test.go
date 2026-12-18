
package chain

import (
	"math"
	"testing"
	"time"
)

func newTestWallet(t *testing.T) (*KeyPair, string) {
	t.Helper()
	key, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	address, err := AddressFromPublicKey(key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return key, address
}

func signedTestTx(t *testing.T, key *KeyPair, to string, amount uint64) Transaction {
	t.Helper()
	tx := Transaction{To: to, Amount: amount}
	if err := tx.Sign(key); err != nil {
		t.Fatal(err)
	}
	return tx
}

func mustAddBlock(t *testing.T, c *Chain, data string) Block {
	t.Helper()
	block, err := c.AddBlock(data)
	if err != nil {
		t.Fatal(err)
	}
	return block
}

func TestNewCreatesValidGenesis(t *testing.T) {
	c := New()
	if len(c.Blocks) != 1 {
		t.Fatalf("expected one genesis block, got %d", len(c.Blocks))
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("new chain should be valid: %v", err)
	}
}

func TestNewWithAllocations(t *testing.T) {
	key, address := newTestWallet(t)
	_ = key

	c, err := NewWithAllocations(map[string]uint64{address: 500})
	if err != nil {
		t.Fatal(err)
	}
	balance, err := c.Balance(address)
	if err != nil {
		t.Fatal(err)
	}
	if balance != 500 {
		t.Fatalf("balance = %d, want 500", balance)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestNewWithAllocationsRejectsInvalidValues(t *testing.T) {
	for _, allocations := range []map[string]uint64{
		{"": 10},
		{" Alice ": 10},
		{"Alice": 0},
	} {
		if _, err := NewWithAllocations(allocations); err == nil {
			t.Fatalf("expected invalid allocation to be rejected: %#v", allocations)
		}
	}
}

func TestGenesisAllocationIsCommittedByHash(t *testing.T) {
	_, address := newTestWallet(t)
	c, err := NewWithAllocations(map[string]uint64{address: 100})
	if err != nil {
		t.Fatal(err)
	}

	c.Blocks[0].GenesisAllocations[address] = 200
	if err := c.Validate(); err == nil {
		t.Fatal("expected changed genesis allocation to invalidate hash")
	}
}

func TestAddBlockLinksAndValidates(t *testing.T) {
	c := New()
	first := mustAddBlock(t, c, "first")
	second := mustAddBlock(t, c, "second")

	if first.PreviousHash != c.Blocks[0].Hash {
		t.Fatal("first block does not link to genesis")
	}
	if second.PreviousHash != first.Hash {
		t.Fatal("second block does not link to first block")
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}


func TestAddTransactionBlockRequiresSignature(t *testing.T) {
	_, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{sender: 100})
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.AddTransactionBlock([]Transaction{
		{From: sender, To: receiver, Amount: 10},
	})
	if err == nil {
		t.Fatal("unsigned transaction should be rejected")
	}
	if len(c.Blocks) != 1 {
		t.Fatal("chain changed after rejected transaction")
	}
}


func TestAddTransactionBlockRejectsFaucet(t *testing.T) {
	_, receiver := newTestWallet(t)
	c := New()

	_, err := c.AddTransactionBlock([]Transaction{
		{From: "Faucet", To: receiver, Amount: 10},
	})
	if err == nil {
		t.Fatal("unsigned Faucet transaction should be rejected")
	}
}

func TestAddTransactionBlockWithValidSignature(t *testing.T) {
	senderKey, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{sender: 100})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedTestTx(t, senderKey, receiver, 40)
	block, err := c.AddTransactionBlock([]Transaction{tx})
	if err != nil {
		t.Fatal(err)
	}
	if len(block.Transactions) != 1 {
		t.Fatal("expected one transaction")
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}

	fromBalance, _ := c.Balance(sender)
	toBalance, _ := c.Balance(receiver)
	if fromBalance != 60 || toBalance != 40 {
		t.Fatalf("unexpected balances: sender=%d receiver=%d", fromBalance, toBalance)
	}
}

func TestAddTransactionBlockRejectsTamperedTransaction(t *testing.T) {
	key, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)
	c, err := NewWithAllocations(map[string]uint64{sender: 100})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedTestTx(t, key, receiver, 20)
	tx.Amount = 90

	if _, err := c.AddTransactionBlock([]Transaction{tx}); err == nil {
		t.Fatal("tampered transaction should be rejected")
	}
}

func TestAddTransactionBlockRejectsInsufficientBalance(t *testing.T) {
	key, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)
	c, err := NewWithAllocations(map[string]uint64{sender: 10})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedTestTx(t, key, receiver, 20)
	if _, err := c.AddTransactionBlock([]Transaction{tx}); err == nil {
		t.Fatal("expected insufficient balance error")
	}
	if len(c.Blocks) != 1 {
		t.Fatal("chain changed after rejected transaction")
	}
}

func TestAddTransactionBlockRejectsEmptyList(t *testing.T) {
	if _, err := New().AddTransactionBlock(nil); err == nil {
		t.Fatal("expected empty transaction list to be rejected")
	}
}

func TestValidateDetectsBlockTampering(t *testing.T) {
	c := New()
	mustAddBlock(t, c, "original")
	c.Blocks[1].Data = "tampered"
	if err := c.Validate(); err == nil {
		t.Fatal("expected tampering to be detected")
	}
}

func TestValidateRejectsRehashedGenesisTampering(t *testing.T) {
	c := New()
	c.Blocks[0].Data = "tampered"
	c.Blocks[0].Hash = calculateHash(c.Blocks[0])
	if err := c.Validate(); err == nil {
		t.Fatal("expected invalid genesis to be rejected")
	}
}

func TestValidateRejectsNilAndEmptyChain(t *testing.T) {
	var nilChain *Chain
	if err := nilChain.Validate(); err == nil {
		t.Fatal("expected nil chain error")
	}
	if err := (&Chain{}).Validate(); err == nil {
		t.Fatal("expected empty chain error")
	}
}

func TestNextBlockIndex(t *testing.T) {
	if _, err := nextBlockIndex(math.MaxInt); err == nil {
		t.Fatal("expected overflow error")
	}
	got, err := nextBlockIndex(math.MaxInt - 1)
	if err != nil || got != math.MaxInt {
		t.Fatalf("unexpected result: %d, %v", got, err)
	}
}

func TestAddBlockRejectsInvalidChain(t *testing.T) {
	c := New()
	c.Blocks[0].Data = "tampered"
	if _, err := c.AddBlock("new"); err == nil {
		t.Fatal("expected invalid chain to be rejected")
	}
}
func TestAddTransactionBlockCopiesTransactionBytes(t *testing.T) {
	key, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{sender: 100})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedTestTx(t, key, receiver, 10)

	_, err = c.AddTransactionBlock([]Transaction{tx})
	if err != nil {
		t.Fatal(err)
	}

	tx.Signature[0] ^= 0xff
	tx.PublicKey[0] ^= 0xff

	if err := c.Validate(); err != nil {
		t.Fatalf("chain changed after modifying original transaction: %v", err)
	}
}

func TestAddTransactionBlockReturnsIndependentTransactionBytes(t *testing.T) {
	key, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{sender: 100})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedTestTx(t, key, receiver, 10)

	block, err := c.AddTransactionBlock([]Transaction{tx})
	if err != nil {
		t.Fatal(err)
	}

	block.Transactions[0].Signature[0] ^= 0xff
	block.Transactions[0].PublicKey[0] ^= 0xff

	if err := c.Validate(); err != nil {
		t.Fatalf("chain changed after modifying returned block: %v", err)
	}
}
func TestCalculateHashSeparatesBlockFields(t *testing.T) {
	timestamp := time.Unix(1700000000, 0).UTC()

	first := Block{
		Index:        1,
		Timestamp:    timestamp,
		Data:         "alpha|beta",
		ChainID:      "gamma",
		PreviousHash: "previous",
	}

	second := Block{
		Index:        1,
		Timestamp:    timestamp,
		Data:         "alpha",
		ChainID:      "beta|gamma",
		PreviousHash: "previous",
	}

	if calculateHash(first) == calculateHash(second) {
		t.Fatal("different block fields must produce different hashes")
	}
}
func TestAddBlockTimestampDoesNotGoBackwards(t *testing.T) {
	c := New()
	mustAddBlock(t, c, "first")

	last := &c.Blocks[len(c.Blocks)-1]
	last.Timestamp = time.Now().Add(time.Hour).UTC()
	last.Hash = calculateHash(*last)

	block := mustAddBlock(t, c, "second")

	if block.Timestamp.Before(last.Timestamp) {
		t.Fatal("new block timestamp went backwards")
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestAddTransactionBlockTimestampDoesNotGoBackwards(t *testing.T) {
	senderKey, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{sender: 100})
	if err != nil {
		t.Fatal(err)
	}

	firstTx := signedTestTx(t, senderKey, receiver, 10)
	if _, err := c.AddTransactionBlock([]Transaction{firstTx}); err != nil {
		t.Fatal(err)
	}

	last := &c.Blocks[len(c.Blocks)-1]
	last.Timestamp = time.Now().Add(time.Hour).UTC()
	last.Hash = calculateHash(*last)
	previousTimestamp := last.Timestamp

	secondTx := Transaction{
		To:     receiver,
		Amount: 10,
		Nonce:  1,
	}
	if err := secondTx.Sign(senderKey); err != nil {
		t.Fatal(err)
	}

	block, err := c.AddTransactionBlock([]Transaction{secondTx})
	if err != nil {
		t.Fatal(err)
	}

	if block.Timestamp.Before(previousTimestamp) {
		t.Fatal("transaction block timestamp went backwards")
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
