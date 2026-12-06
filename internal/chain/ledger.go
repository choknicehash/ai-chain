
package chain

import (
	"fmt"
	"math"
)

func applyTransaction(
	tx Transaction,
	balances map[string]uint64,
	nonces map[string]uint64,
) error {
	if err := tx.VerifyAuthorization(); err != nil {
		return fmt.Errorf("authorization failed: %w", err)
	}

	expectedNonce := nonces[tx.From]
	if tx.Nonce != expectedNonce {
		return fmt.Errorf(
			"invalid nonce for %s: got %d, expected %d",
			tx.From,
			tx.Nonce,
			expectedNonce,
		)
	}

	// Reserve MaxUint64 because the next nonce cannot be represented.
	if expectedNonce == math.MaxUint64 {
		return fmt.Errorf("nonce limit reached for %s", tx.From)
	}

	if balances[tx.From] < tx.Amount {
		return fmt.Errorf("insufficient balance for %s", tx.From)
	}

	if math.MaxUint64-balances[tx.To] < tx.Amount {
		return fmt.Errorf("balance overflow for %s", tx.To)
	}

	balances[tx.From] -= tx.Amount
	balances[tx.To] += tx.Amount
	nonces[tx.From]++

	return nil
}

func (c *Chain) calculateLedgerState() (
	map[string]uint64,
	map[string]uint64,
	error,
) {
	if c == nil {
		return nil, nil, fmt.Errorf("chain is nil")
	}

	if len(c.Blocks) == 0 {
		return nil, nil, fmt.Errorf("chain has no genesis block")
	}

	balances := make(map[string]uint64)
	nonces := make(map[string]uint64)

	allocations := c.Blocks[0].GenesisAllocations

	if err := validateGenesisAllocations(allocations); err != nil {
		return nil, nil, fmt.Errorf("invalid genesis supply: %w", err)
	}

	for address, amount := range allocations {
		balances[address] = amount
	}

	for i := 1; i < len(c.Blocks); i++ {
		block := c.Blocks[i]

		for j, tx := range block.Transactions {
			if err := applyTransaction(tx, balances, nonces); err != nil {
				return nil, nil, fmt.Errorf(
					"block %d transaction %d: %w",
					i,
					j,
					err,
				)
			}
		}
	}

	return balances, nonces, nil
}

func (c *Chain) calculateBalances() (map[string]uint64, error) {
	balances, _, err := c.calculateLedgerState()
	if err != nil {
		return nil, err
	}
	return balances, nil
}

// NextNonce returns the next valid nonce for an account.
func (c *Chain) NextNonce(address string) (uint64, error) {
	if c == nil {
		return 0, fmt.Errorf("chain is nil")
	}

	if address == "" || address != trimSpace(address) {
		return 0, fmt.Errorf("invalid account address")
	}

	if err := c.Validate(); err != nil {
		return 0, fmt.Errorf("invalid chain: %w", err)
	}

	_, nonces, err := c.calculateLedgerState()
	if err != nil {
		return 0, err
	}

	return nonces[address], nil
}
