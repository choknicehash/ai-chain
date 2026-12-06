
package chain

import (
	"math"
	"testing"
)

func TestCalculateBalancesProcessesSignedTransactions(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	bobKey, bob := newTestWallet(t)
	_, charlie := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{alice: 100})
	if err != nil {
		t.Fatal(err)
	}

	first := signedTestTx(t, aliceKey, bob, 60)
	second := signedTestTx(t, bobKey, charlie, 20)

	if _, err := c.AddTransactionBlock([]Transaction{first, second}); err != nil {
		t.Fatal(err)
	}

	balances, err := c.calculateBalances()
	if err != nil {
		t.Fatal(err)
	}
	if balances[alice] != 40 || balances[bob] != 40 || balances[charlie] != 20 {
		t.Fatalf("unexpected balances: %#v", balances)
	}
}

func TestCalculateBalancesRejectsOverspending(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	_, bob := newTestWallet(t)
	c, err := NewWithAllocations(map[string]uint64{alice: 100})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedTestTx(t, aliceKey, bob, 150)
	if _, err := c.AddTransactionBlock([]Transaction{tx}); err == nil {
		t.Fatal("expected overspending to be rejected")
	}
}

func TestCalculateBalancesRejectsNilChain(t *testing.T) {
	var c *Chain
	if _, err := c.calculateBalances(); err == nil {
		t.Fatal("expected nil chain to be rejected")
	}
}

func TestCalculateBalancesRejectsOverflow(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	bobKey, bob := newTestWallet(t)
	_, charlie := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{
		alice: math.MaxUint64,
		bob:   1,
	})
	if err != nil {
		t.Fatal(err)
	}

	first := signedTestTx(t, aliceKey, charlie, math.MaxUint64)
	if _, err := c.AddTransactionBlock([]Transaction{first}); err != nil {
		t.Fatal(err)
	}

	second := signedTestTx(t, bobKey, charlie, 1)
	if _, err := c.AddTransactionBlock([]Transaction{second}); err == nil {
		t.Fatal("expected balance overflow to be rejected")
	}
}

func TestCalculateBalancesRejectsTamperedStoredTransaction(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	_, bob := newTestWallet(t)
	c, err := NewWithAllocations(map[string]uint64{alice: 100})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedTestTx(t, aliceKey, bob, 10)
	block, err := c.AddTransactionBlock([]Transaction{tx})
	if err != nil {
		t.Fatal(err)
	}

	block.Transactions[0].Amount = 20
	c.Blocks[1] = block
	c.Blocks[1].Hash = calculateHash(c.Blocks[1])

	if _, err := c.calculateBalances(); err == nil {
		t.Fatal("expected invalid signature to be rejected")
	}
}
