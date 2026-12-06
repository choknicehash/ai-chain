
package chain

import "testing"

func TestBalance(t *testing.T) {
	c := New()

	_, err := c.AddTransactionBlock([]Transaction{
		{From: "Faucet", To: "Alice", Amount: 100},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.AddTransactionBlock([]Transaction{
		{From: "Alice", To: "Bob", Amount: 30},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.AddTransactionBlock([]Transaction{
		{From: "Bob", To: "Charlie", Amount: 10},
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		address string
		want    uint64
	}{
		{"Alice", 70},
		{"Bob", 20},
		{"Charlie", 10},
		{"Unknown", 0},
	}

	for _, test := range tests {
		got, err := c.Balance(test.address)
		if err != nil {
			t.Fatalf("Balance(%s) error: %v", test.address, err)
		}

		if got != test.want {
			t.Errorf(
				"Balance(%s) = %d, want %d",
				test.address,
				got,
				test.want,
			)
		}
	}
}

func TestBalanceRejectsEmptyAddress(t *testing.T) {
	c := New()

	_, err := c.Balance("")
	if err == nil {
		t.Fatal("expected error for empty address")
	}
}

func TestBalanceRejectsNilChain(t *testing.T) {
	var c *Chain

	_, err := c.Balance("Alice")
	if err == nil {
		t.Fatal("expected error for nil chain")
	}
}
func TestBalanceRejectsTamperedChain(t *testing.T) {
	c := New()

	_, err := c.AddTransactionBlock([]Transaction{
		{From: "Faucet", To: "Alice", Amount: 100},
	})
	if err != nil {
		t.Fatal(err)
	}

	c.Blocks[1].Transactions[0].Amount = 200

	_, err = c.Balance("Alice")
	if err == nil {
		t.Fatal("expected balance to reject tampered chain")
	}
}

func TestBalanceRejectsAddressSurroundingWhitespace(t *testing.T) {
	c := New()

	_, err := c.Balance(" Alice ")
	if err == nil {
		t.Fatal("expected error for address with surrounding whitespace")
	}
}
