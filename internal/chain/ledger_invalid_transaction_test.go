
package chain

import "testing"

func TestAddTransactionBlockRejectsZeroAmountAtomically(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	_, bob := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{
		alice: 100,
	})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedTestTx(t, aliceKey, bob, 10)

	// Tamper with the signed transaction.
	tx.Amount = 0

	if _, err := c.AddTransactionBlock([]Transaction{tx}); err == nil {
		t.Fatal("zero-amount transaction should be rejected")
	}

	if len(c.Blocks) != 1 {
		t.Fatalf("block count = %d, want 1", len(c.Blocks))
	}

	aliceBalance, err := c.Balance(alice)
	if err != nil {
		t.Fatal(err)
	}
	if aliceBalance != 100 {
		t.Fatalf("Alice balance = %d, want 100", aliceBalance)
	}

	bobBalance, err := c.Balance(bob)
	if err != nil {
		t.Fatal(err)
	}
	if bobBalance != 0 {
		t.Fatalf("Bob balance = %d, want 0", bobBalance)
	}

	nonce, err := c.NextNonce(alice)
	if err != nil {
		t.Fatal(err)
	}
	if nonce != 0 {
		t.Fatalf("Alice nonce = %d, want 0", nonce)
	}
}
