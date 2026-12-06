
package chain

import "testing"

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

	_, err = c.AddTransactionBlock([]Transaction{
		{From: "Alice", To: "Bob", Amount: 150},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = c.calculateBalances()
	if err == nil {
		t.Fatal("expected overspending to be rejected")
	}
}

func TestCalculateBalancesRejectsNilChain(t *testing.T) {
	var c *Chain

	_, err := c.calculateBalances()
	if err == nil {
		t.Fatal("expected nil chain to be rejected")
	}
}
