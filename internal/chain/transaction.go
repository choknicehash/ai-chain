
package chain

import (
	"fmt"
	"strings"
)

type Transaction struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount uint64 `json:"amount"`
}

func (t Transaction) Validate() error {
	if strings.TrimSpace(t.From) == "" {
		
func (t Transaction) Validate() error {
	if strings.TrimSpace(t.From) == "" {
		return fmt.Errorf("transaction sender is required")
	}

	if strings.TrimSpace(t.To) == "" {
		return fmt.Errorf("transaction receiver is required")
	}

	if t.From != strings.TrimSpace(t.From) {
		return fmt.Errorf("transaction sender has surrounding whitespace")
	}

	if t.To != strings.TrimSpace(t.To) {
		return fmt.Errorf("transaction receiver has surrounding whitespace")
	}

	if t.From == t.To {
		return fmt.Errorf("sender and receiver must be different")
	}

	if t.Amount == 0 {
		return fmt.Errorf("transaction amount must be greater than zero")
	}

	return nil
}

}
