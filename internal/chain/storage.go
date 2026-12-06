
package chain

import (
	"encoding/json"
	"fmt"
	"os"
)

func (c *Chain) SaveToFile(filename string) error {
	if err := c.Validate(); err != nil {
		return fmt.Errorf("cannot save invalid chain: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

func LoadFromFile(filename string) (*Chain, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var blockchain Chain
	if err := json.Unmarshal(data, &blockchain); err != nil {
		return nil, err
	}

	if err := blockchain.Validate(); err != nil {
		return nil, fmt.Errorf("loaded chain is invalid: %w", err)
	}

	return &blockchain, nil
}
