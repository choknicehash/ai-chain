
package chain

import "testing"

func TestBalance(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	bobKey, bob := newTestWallet(t)
	_, charlie := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{alice: 100})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.AddTransactionBlock([]Transaction{
		signedTestTx(t, aliceKey, bob, 30),
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := c.AddTransactionBlock([]Transaction{
		signedTestTx(t, bobKey, charlie, 10),
	}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		address string
		want    uint64
	}{
		{alice, 70},
		{bob, 20},
		{charlie, 10},
		{"unknown-address", 0},
	}

	for _, test := range tests {
		got, err := c.Balance(test.address)
		if err != nil {
			t.Fatalf("Balance(%s): %v", test.address, err)
		}
		if got != test.want {
			t.Errorf("Balance(%s) = %d, want %d", test.address, got, test.want)
		}
	}
}

func TestBalanceRejectsInvalidInput(t *testing.T) {
	c := New()

	if _, err := c.Balance(""); err == nil {
		t.Fatal("expected empty address error")
	}
	if _, err := c.Balance(" Alice "); err == nil {
		t.Fatal("expected whitespace address error")
	}

	var nilChain *Chain
	if _, err := nilChain.Balance("Alice"); err == nil {
		t.Fatal("expected nil chain error")
	}
}

func TestBalanceRejectsTamperedChain(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	_, bob := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{alice: 100})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.AddTransactionBlock([]Transaction{
		signedTestTx(t, aliceKey, bob, 10),
	}); err != nil {
		t.Fatal(err)
	}

	c.Blocks[1].Transactions[0].Amount = 20
	if _, err := c.Balance(alice); err == nil {
		t.Fatal("expected balance to reject tampered chain")
	}
}
