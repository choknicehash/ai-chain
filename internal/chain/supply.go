
package chain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
)

const MaxSupply uint64 = math.MaxUint64

// validateAccountAddress checks the canonical AI Chain address format.
func validateAccountAddress(address string) error {
	if len(address) != len("aic_")+sha256.Size*2 ||
		address[:4] != "aic_" {
		return fmt.Errorf("invalid account address")
	}

	addressHash := address[4:]
	decoded, err := hex.DecodeString(addressHash)
	if err != nil || hex.EncodeToString(decoded) != addressHash {
		return fmt.Errorf("invalid account address")
	}

	return nil
}

// validateGenesisAllocations validates addresses and total genesis supply.
func validateGenesisAllocations(allocations map[string]uint64) error {
	var total uint64

	for address, amount := range allocations {
		if err := validateAccountAddress(address); err != nil {
			return fmt.Errorf("invalid genesis allocation address: %w", err)
		}

		if amount == 0 {
			return fmt.Errorf("genesis allocation must be greater than zero")
		}

		if math.MaxUint64-total < amount {
			return fmt.Errorf(
				"genesis allocations exceed maximum supply of %d",
				MaxSupply,
			)
		}

		total += amount
	}

	return nil
}
