
package chain

import (
	"fmt"
	"strings"
)

// Balance returns the current balance of an account.
func (c *Chain) Balance(address string) (uint64, error) {
	if c == nil {
		return 0, fmt.Errorf("chain is nil")
	}

	if strings.TrimSpace(address) == "" {
		return 0, fmt.Errorf("account address is required")
	}
	if address != strings.TrimSpace(address) {
    return 0, fmt.Errorf("account address has surrounding whitespace")
}

	if err := c.Validate(); err != nil {
		return 0, fmt.Errorf("invalid chain: %w", err)
	}

	balances, err := c.calculateBalances()
	if err != nil {
		return 0, fmt.Errorf("cannot calculate balances: %w", err)
	}

	return balances[address], nil
}
