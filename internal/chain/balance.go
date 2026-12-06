
package chain

import (
	"fmt"
	"math"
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

	var received uint64
	var sent uint64

	for _, block := range c.Blocks {
		for _, tx := range block.Transactions {
			if tx.To == address {
				if math.MaxUint64-received < tx.Amount {
					return 0, fmt.Errorf("received balance overflow")
				}
				received += tx.Amount
			}

			if tx.From == address {
				if math.MaxUint64-sent < tx.Amount {
					return 0, fmt.Errorf("sent balance overflow")
				}
				sent += tx.Amount
			}
		}
	}

	if sent > received {
		return 0, fmt.Errorf("insufficient balance history for %s", address)
	}

	return received - sent, nil
}
