
package chain

import "testing"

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

	if balances[alice] != 40 ||
		balances[bob] != 40 ||
		balances[charlie] != 20 {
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

func TestAddTransactionBlockIsAtomic(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	bobKey, bob := newTestWallet(t)
	_, charlie := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{alice: 100})
	if err != nil {
		t.Fatal(err)
	}

	first := signedTestTx(t, aliceKey, bob, 30)
	second := signedTestTx(t, bobKey, charlie, 40)

	if _, err := c.AddTransactionBlock([]Transaction{first, second}); err == nil {
		t.Fatal("expected batch with overspending to fail")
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
			t.Fatalf("Balance(%s): %v", test.address, err)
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

func TestCalculateBalancesRejectsNilChain(t *testing.T) {
	var c *Chain

	if _, err := c.calculateBalances(); err == nil {
		t.Fatal("expected nil chain to be rejected")
	}
}

func TestCalculateBalancesPreservesMaximumSupply(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	_, charlie := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{
		alice: MaxSupply,
	})
	if err != nil {
		t.Fatal(err)
	}

	tx := signedTestTx(t, aliceKey, charlie, MaxSupply)

	if _, err := c.AddTransactionBlock([]Transaction{tx}); err != nil {
		t.Fatal(err)
	}

	balances, err := c.calculateBalances()
	if err != nil {
		t.Fatal(err)
	}

	if balances[alice] != 0 {
		t.Fatalf("Alice balance = %d, want 0", balances[alice])
	}

	if balances[charlie] != MaxSupply {
		t.Fatalf(
			"Charlie balance = %d, want %d",
			balances[charlie],
			MaxSupply,
		)
	}

	if err := c.Validate(); err != nil {
		t.Fatalf("chain should be valid: %v", err)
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

func TestApplyTransactionRejectsBalanceOverflow(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	_, bob := newTestWallet(t)

	tx := signedTestTx(t, aliceKey, bob, 1)

	balances := map[string]uint64{
		alice: 1,
		bob:   ^uint64(0),
	}
	nonces := map[string]uint64{}

	err := applyTransaction(tx, balances, nonces, DefaultChainID)
	if err == nil {
		t.Fatal("expected balance overflow to be rejected")
	}

	if balances[alice] != 1 || balances[bob] != ^uint64(0) {
		t.Fatal("balances changed after overflow was rejected")
	}

	if nonces[alice] != 0 {
		t.Fatal("nonce changed after overflow was rejected")
	}
}
func TestApplyTransactionRejectsNonceOverflow(t *testing.T) {
    keyPair, err := GenerateKeyPair()
    if err != nil {
        t.Fatal(err)
    }

    _, receiver := newTestWallet(t)

    sender, err := AddressFromPublicKey(keyPair.PublicKey)
    if err != nil {
        t.Fatal(err)
    }

    tx := Transaction{
        To:     receiver,
        Amount: 1,
        Nonce:  ^uint64(0),
    }

    if err := tx.Sign(keyPair); err != nil {
        t.Fatal(err)
    }

    balances := map[string]uint64{
        sender:   10,
        receiver: 0,
    }
    nonces := map[string]uint64{
        sender: ^uint64(0),
    }

    err = applyTransaction(tx, balances, nonces, DefaultChainID)
    if err == nil {
        t.Fatal("expected nonce overflow to be rejected")
    }

    if balances[sender] != 10 || balances[receiver] != 0 {
        t.Fatal("balances changed after nonce overflow was rejected")
    }

    if nonces[sender] != ^uint64(0) {
        t.Fatal("nonce changed after overflow was rejected")
    }
}
func TestApplyTransactionRejectsDuplicateNonce(t *testing.T) {
    aliceKey, alice := newTestWallet(t)
    _, bob := newTestWallet(t)

    first := signedTestTx(t, aliceKey, bob, 10)
    second := signedTestTx(t, aliceKey, bob, 10)

    balances := map[string]uint64{
        alice: 100,
        bob:   0,
    }
    nonces := map[string]uint64{}

    if err := applyTransaction(first, balances, nonces, DefaultChainID); err != nil {
        t.Fatal(err)
    }

    err := applyTransaction(second, balances, nonces, DefaultChainID)
    if err == nil {
        t.Fatal("duplicate nonce transaction should be rejected")
    }

    if balances[alice] != 90 || balances[bob] != 10 {
        t.Fatal("balances changed after duplicate transaction was rejected")
    }

    if nonces[alice] != 1 {
        t.Fatalf("nonce = %d, want 1", nonces[alice])
    }
}
func TestAddTransactionBlockRejectsZeroAmountWithoutChangingState(t *testing.T) {
    aliceKey, alice := newTestWallet(t)
    _, bob := newTestWallet(t)

    c, err := NewWithAllocations(map[string]uint64{alice: 100})
    if err != nil {
        t.Fatal(err)
    }

    tx := signedTestTx(t, aliceKey, bob, 10)
    tx.Amount = 0

    if _, err := c.AddTransactionBlock([]Transaction{tx}); err == nil {
        t.Fatal("zero amount transaction should be rejected")
    }

    if len(c.Blocks) != 1 {
        t.Fatal("chain changed after zero amount transaction was rejected")
    }

    aliceBalance, err := c.Balance(alice)
    if err != nil {
        t.Fatal(err)
    }

    bobBalance, err := c.Balance(bob)
    if err != nil {
        t.Fatal(err)
    }

    if aliceBalance != 100 || bobBalance != 0 {
        t.Fatal("balances changed after zero amount transaction was rejected")
    }
}
