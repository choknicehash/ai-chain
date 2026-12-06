
package chain

import (
	"fmt"
	"math"
)

func (c *Chain) calculateBalances() (map[string]uint64, error) {
	if c == nil {
		return nil, fmt.Errorf("chain is nil")
	}

	if len(c.Blocks) == 0 {
		return nil, fmt.Errorf("chain has no genesis block")
	}

	balances := make(map[string]uint64)

	allocations := c.Blocks[0].GenesisAllocations

	if err := validateGenesisAllocations(allocations); err != nil {
		return nil, fmt.Errorf("invalid genesis supply: %w", err)
	}

	for address, amount := range allocations {
		balances[address] = amount
	}

	for i := 1; i < len(c.Blocks); i++ {
		block := c.Blocks[i]

		for j, tx := range block.Transactions {
			if err := tx.VerifyAuthorization(); err != nil {
				return nil, fmt.Errorf(
					"block %d transaction %d authorization failed: %w",
					i, j, err,
				)
			}

			if balances[tx.From] < tx.Amount {
				return nil, fmt.Errorf(
					"insufficient balance for %s",
					tx.From,
				)
			}

			balances[tx.From] -= tx.Amount

			if math.MaxUint64-balances[tx.To] < tx.Amount {
				return nil, fmt.Errorf(
					"balance overflow for %s",
					tx.To,
				)
			}

			balances[tx.To] += tx.Amount
		}
	}

	return balances, nil
}
