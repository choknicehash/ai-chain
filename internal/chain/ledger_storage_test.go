
package chain

import (
	"path/filepath"
	"testing"
)

func TestSaveAndLoadPreservesBalancesAndNonces(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	bobKey, bob := newTestWallet(t)
	_, charlie := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{
		alice: 100,
	})
	if err != nil {
		t.Fatal(err)
	}

	first := signedNonceTestTx(t, aliceKey, bob, 60, 0)
	second := signedNonceTestTx(t, bobKey, charlie, 20, 0)

	if _, err := c.AddTransactionBlock([]Transaction{first, second}); err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "chain.json")

	if err := c.SaveToFile(filename); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadFromFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		address string
		balance uint64
		nonce   uint64
	}{
		{alice, 40, 1},
		{bob, 40, 1},
		{charlie, 20, 0},
	}

	for _, test := range tests {
		balance, err := loaded.Balance(test.address)
		if err != nil {
			t.Fatal(err)
		}
		if balance != test.balance {
			t.Errorf(
				"balance mismatch: got %d, want %d",
				balance,
				test.balance,
			)
		}

		nonce, err := loaded.NextNonce(test.address)
		if err != nil {
			t.Fatal(err)
		}
		if nonce != test.nonce {
			t.Errorf(
				"nonce mismatch: got %d, want %d",
				nonce,
				test.nonce,
			)
		}
	}
}
