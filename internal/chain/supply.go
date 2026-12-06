
package chain

import (
	"fmt"
	"math"
)

// MaxSupply is the maximum total supply supported by uint64.
const MaxSupply uint64 = math.MaxUint64

// validateGenesisAllocations ensures the total genesis supply
// does not exceed the maximum supported supply.
func validateGenesisAllocations(allocations map[string]uint64) error {
	var total uint64

	for address, amount := range allocations {
		if address == "" || address != trimSpace(address) {
			return fmt.Errorf("invalid genesis allocation address")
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

