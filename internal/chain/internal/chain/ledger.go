
package chain

import (
	"fmt"
	"math"
)

// calculateBalances processes transactions in chronological order.
// Faucet is a demo-only source of initial funds.
func (c *Chain) calculateBalances() (map[string]uint64, error) {
	if c == nil {
		return nil, fmt.Errorf("chain is nil")
	}

	balances := make(map[string]uint64)

	for i, block := range c.Blocks {
		for j, tx := range block.Transactions {
			if err := tx.Validate(); err != nil {
				return nil, fmt.Errorf(
					"block %d transaction %d is invalid: %w",
					i, j, err,
				)
			}

			if tx.From != "Faucet" {
				if balances[tx.From] < tx.Amount {
					return nil, fmt.Errorf(
						"insufficient balance for %s",
						tx.From,
					)
				}
				balances[tx.From] -= tx.Amount
			}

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
