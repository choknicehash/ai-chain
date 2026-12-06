
package chain

import (
	"math"
	"testing"
)

func TestCalculateBalances(t *testing.T) {
	c := New()

	_, err := c.AddTransactionBlock([]Transaction{
		{From: "Faucet", To: "Alice", Amount: 100},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = c.AddTransactionBlock([]Transaction{
		{From: "Alice", To: "Bob", Amount: 30},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	balances, err := c.calculateBalances()
	if err != nil {
		t.Fatalf("unexpected balance calculation error: %v", err)
	}

	if balances["Alice"] != 70 {
		t.Fatalf("expected Alice balance 70, got %d", balances["Alice"])
	}

	if balances["Bob"] != 30 {
		t.Fatalf("expected Bob balance 30, got %d", balances["Bob"])
	}
}

func TestCalculateBalancesRejectsOverspending(t *testing.T) {
	c := New()

	_, err := c.AddTransactionBlock([]Transaction{
		{From: "Faucet", To: "Alice", Amount: 100},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	blocksBefore := len(c.Blocks)

	_, err = c.AddTransactionBlock([]Transaction{
		{From: "Alice", To: "Bob", Amount: 150},
	})
	if err == nil {
		t.Fatal("expected overspending transaction to be rejected")
	}

	if len(c.Blocks) != blocksBefore {
		t.Fatal("chain changed after rejected transaction")
	}

	balances, err := c.calculateBalances()
	if err != nil {
		t.Fatalf("unexpected balance calculation error: %v", err)
	}

	if balances["Alice"] != 100 {
		t.Fatalf("expected Alice balance 100, got %d", balances["Alice"])
	}
	if balances["Bob"] != 0 {
		t.Fatalf("expected Bob balance 0, got %d", balances["Bob"])
	}
}

func TestCalculateBalancesRejectsNilChain(t *testing.T) {
	var c *Chain

	_, err := c.calculateBalances()
	if err == nil {
		t.Fatal("expected nil chain to be rejected")
	}
}
func TestAddTransactionBlockRejectsBalanceOverflow(t *testing.T) {
	c := New()

	_, err := c.AddTransactionBlock([]Transaction{
		{From: "Faucet", To: "Alice", Amount: math.MaxUint64},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	blocksBefore := len(c.Blocks)

	_, err = c.AddTransactionBlock([]Transaction{
		{From: "Faucet", To: "Alice", Amount: 1},
	})
	if err == nil {
		t.Fatal("expected balance overflow to be rejected")
	}

	if len(c.Blocks) != blocksBefore {
		t.Fatal("chain changed after rejected overflow transaction")
	}

	balances, err := c.calculateBalances()
	if err != nil {
		t.Fatalf("unexpected balance calculation error: %v", err)
	}

	if balances["Alice"] != math.MaxUint64 {
		t.Errorf("expected Alice balance %d, got %d", uint64(math.MaxUint64), balances["Alice"])
	}
}

func TestCalculateBalancesRejectsMalformedTransaction(t *testing.T) {
	c := New()

	c.Blocks[0].Transactions = append(
		c.Blocks[0].Transactions,
		Transaction{
			From:   "Faucet",
			To:     "Alice",
			Amount: 10,
		},
		Transaction{
			From:   " Alice ",
			To:     "Bob",
			Amount: 1,
		},
	)

	balances, err := c.calculateBalances()

	if err == nil {
		t.Fatal("expected malformed transaction to be rejected")
	}

	if balances != nil {
		t.Fatal("expected nil balances after invalid transaction")
	}
}

