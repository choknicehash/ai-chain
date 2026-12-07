
package chain

import (
	"math"
	"testing"
)

func TestMaxSupplyConstant(t *testing.T) {
	if MaxSupply != math.MaxUint64 {
		t.Fatalf(
			"MaxSupply = %d, want %d",
			MaxSupply,
			uint64(math.MaxUint64),
		)
	}
}

func TestGenesisAllowsMaximumSupply(t *testing.T) {
	allocations := map[string]uint64{
		"Alice": MaxSupply,
	}

	c, err := NewWithAllocations(allocations)
	if err != nil {
		t.Fatalf("maximum supply should be accepted: %v", err)
	}

	if err := c.Validate(); err != nil {
		t.Fatalf("chain should be valid: %v", err)
	}

	balance, err := c.Balance("Alice")
	if err != nil {
		t.Fatal(err)
	}

	if balance != MaxSupply {
		t.Fatalf("balance = %d, want %d", balance, MaxSupply)
	}
}

func TestGenesisRejectsSupplyOverflow(t *testing.T) {
	allocations := map[string]uint64{
		"Alice": MaxSupply,
		"Bob":   1,
	}

	if _, err := NewWithAllocations(allocations); err == nil {
		t.Fatal("expected genesis supply overflow to be rejected")
	}
}

func TestValidateRejectsTamperedGenesisSupply(t *testing.T) {
	c := New()

	c.Blocks[0].GenesisAllocations = map[string]uint64{
		"Alice": MaxSupply,
		"Bob":   1,
	}

	c.Blocks[0].Hash = calculateHash(c.Blocks[0])

	if err := c.Validate(); err == nil {
		t.Fatal("expected excessive genesis supply to be rejected")
	}
}
func TestGenesisRejectsInvalidAddressFormat(t *testing.T) {
	_, err := NewWithAllocations(map[string]uint64{
		"Alice": 100,
	})

	if err == nil {
		t.Fatal("genesis should reject addresses that are not valid AI Chain addresses")
	}
}
