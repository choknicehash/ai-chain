
package chain

import "testing"

func TestCircularTransfersInSameBlock(t *testing.T) {
	aliceKey, alice := newTestWallet(t)
	bobKey, bob := newTestWallet(t)

	c, err := NewWithAllocations(map[string]uint64{
		alice: 100,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Alice sends 60 to Bob.
	first := signedNonceTestTx(t, aliceKey, bob, 60, 0)

	// Bob sends 25 back to Alice.
	second := signedNonceTestTx(t, bobKey, alice, 25, 0)

	if _, err := c.AddTransactionBlock([]Transaction{
		first,
		second,
	}); err != nil {
		t.Fatalf("circular transfer failed: %v", err)
	}

	tests := []struct {
		address string
		want    uint64
	}{
		{alice, 65},
		{bob, 35},
	}

	for _, test := range tests {
		got, err := c.Balance(test.address)
		if err != nil {
			t.Fatal(err)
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

	for _, address := range []string{alice, bob} {
		nonce, err := c.NextNonce(address)
		if err != nil {
			t.Fatal(err)
		}

		if nonce != 1 {
			t.Errorf(
				"NextNonce(%s) = %d, want 1",
				address,
				nonce,
			)
		}
	}
}
