
package chain

import "testing"

func signedNonceTestTx(
	t *testing.T,
	key *KeyPair,
	to string,
	amount uint64,
	nonce uint64,
) Transaction {
	t.Helper()

	tx := Transaction{
		To:     to,
		Amount: amount,
		Nonce:  nonce,
	}

	if err := tx.Sign(key); err != nil {
		t.Fatal(err)
	}

	return tx
}

func TestNonceStartsAtZero(t *testing.T) {
	key, address := newTestWallet(t)
	_ = key

	c, err := NewWithAllocations(map[string]uint64{address: 100})
	if err != nil {
		t.Fatal(err)
	}

	nonce, err := c.NextNonce(address)
	if err != nil {
		t.Fatal(err)
	}

	if nonce != 0 {
		t.Fatalf("nonce = %d, want 0", nonce)
	}
}

func TestNonceIncrementsAfterTransaction(t *testing.T) {
	key, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{sender: 100})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedNonceTestTx(t, key, receiver, 10, 0)

	if _, err := c.AddTransactionBlock([]Transaction{tx}); err != nil {
		t.Fatal(err)
	}

	nonce, err := c.NextNonce(sender)
	if err != nil {
		t.Fatal(err)
	}

	if nonce != 1 {
		t.Fatalf("nonce = %d, want 1", nonce)
	}
}

func TestNonceRejectsReplayTransaction(t *testing.T) {
	key, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{sender: 100})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedNonceTestTx(t, key, receiver, 10, 0)

	if _, err := c.AddTransactionBlock([]Transaction{tx}); err != nil {
		t.Fatal(err)
	}

	blockCount := len(c.Blocks)

	if _, err := c.AddTransactionBlock([]Transaction{tx}); err == nil {
		t.Fatal("replayed transaction should be rejected")
	}

	if len(c.Blocks) != blockCount {
		t.Fatal("chain changed after replay was rejected")
	}
}

func TestNonceRejectsFutureNonce(t *testing.T) {
	key, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{sender: 100})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedNonceTestTx(t, key, receiver, 10, 1)

	if _, err := c.AddTransactionBlock([]Transaction{tx}); err == nil {
		t.Fatal("future nonce should be rejected")
	}

	if len(c.Blocks) != 1 {
		t.Fatal("chain changed after invalid nonce was rejected")
	}
}

func TestNonceMustBeCoveredBySignature(t *testing.T) {
	key, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	tx := signedNonceTestTx(t, key, receiver, 10, 0)
	tx.Nonce = 1

	if err := tx.VerifyAuthorization(); err == nil {
		t.Fatal("tampered nonce should invalidate signature")
	}

	_ = sender
}

func TestNonceSupportsSequentialTransactions(t *testing.T) {
	key, sender := newTestWallet(t)
	_, receiver := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{sender: 100})
	if err != nil {
		t.Fatal(err)
	}

	first := signedNonceTestTx(t, key, receiver, 10, 0)
	second := signedNonceTestTx(t, key, receiver, 20, 1)

	if _, err := c.AddTransactionBlock([]Transaction{first, second}); err != nil {
		t.Fatal(err)
	}

	nonce, err := c.NextNonce(sender)
	if err != nil {
		t.Fatal(err)
	}

	if nonce != 2 {
		t.Fatalf("nonce = %d, want 2", nonce)
	}
}

