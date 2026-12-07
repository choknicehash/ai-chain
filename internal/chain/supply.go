
package chain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
)

// MaxSupply is the maximum total supply supported by uint64.
const MaxSupply uint64 = math.MaxUint64

// validateGenesisAllocations validates addresses and total genesis supply.
func validateGenesisAllocations(allocations map[string]uint64) error {
	var total uint64

	for address, amount := range allocations {
		if len(address) != len("aic_")+sha256.Size*2 ||
			address[:4] != "aic_" {
			return fmt.Errorf("invalid genesis allocation address")
		}

		addressHash := address[4:]
		decoded, err := hex.DecodeString(addressHash)
		if err != nil || hex.EncodeToString(decoded) != addressHash {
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
