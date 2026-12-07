
package chain

import "testing"

func TestAddTransactionBlockRejectsDuplicateNonceAtomically(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	_, bob := newTestWallet(t)
	_, charlie := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{
		alice: 100,
	})
	if err != nil {
		t.Fatal(err)
	}

	first := signedNonceTestTx(t, aliceKey, bob, 30, 0)
	second := signedNonceTestTx(t, aliceKey, charlie, 40, 0)

	if _, err := c.AddTransactionBlock([]Transaction{first, second}); err == nil {
		t.Fatal("duplicate nonce should be rejected")
	}

	if len(c.Blocks) != 1 {
		t.Fatalf("block count = %d, want 1", len(c.Blocks))
	}

	tests := []struct {
		address string
		want    uint64
	}{
		{alice, 100},
		{bob, 0},
		{charlie, 0},
	}

	for _, test := range tests {
		got, err := c.Balance(test.address)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("Balance(%s) = %d, want %d", test.address, got, test.want)
		}
	}

	nonce, err := c.NextNonce(alice)
	if err != nil {
		t.Fatal(err)
	}
	if nonce != 0 {
		t.Fatalf("Alice nonce = %d, want 0", nonce)
	}
}
