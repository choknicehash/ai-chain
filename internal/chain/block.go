
func (c *Chain) Validate() error {
	if c == nil {
		return fmt.Errorf("chain is nil")
	}

	if err := validateChainID(c.ChainID); err != nil {
		return err
	}

	if len(c.Blocks) == 0 {
		return fmt.Errorf("chain has no genesis block")
	}

	for i, block := range c.Blocks {
		if block.ChainID != c.ChainID {
			return fmt.Errorf("block %d has a different chain ID", i)
		}

		if block.Hash != calculateHash(block) {
			return fmt.Errorf("block %d has an invalid hash", i)
		}

		if i == 0 {
			if block.Index != 0 ||
				block.PreviousHash != "" ||
				!block.Timestamp.Equal(time.Unix(0, 0).UTC()) ||
				block.Data != "AI Chain Genesis" ||
				len(block.Transactions) != 0 {
				return fmt.Errorf("invalid genesis block")
			}

			if err := validateGenesisAllocations(
				block.GenesisAllocations,
			); err != nil {
				return fmt.Errorf("invalid genesis supply: %w", err)
			}

			continue
		}

		if len(block.GenesisAllocations) != 0 {
			return fmt.Errorf(
				"genesis allocations are only allowed in block zero",
			)
		}

		previous := c.Blocks[i-1]

		expectedIndex, err := nextBlockIndex(previous.Index)
		if err != nil {
			return fmt.Errorf(
				"block %d has an invalid index: %w",
				i,
				err,
			)
		}

		if block.Index != expectedIndex {
			return fmt.Errorf("block %d has an invalid index", i)
		}

		if block.PreviousHash != previous.Hash {
			return fmt.Errorf(
				"block %d does not link to the previous block",
				i,
			)
		}

		if block.Timestamp.Before(previous.Timestamp) {
			return fmt.Errorf(
				"block %d has a timestamp before the previous block",
				i,
			)
		}

		for j, tx := range block.Transactions {
			if err := tx.VerifyAuthorizationForChain(c.ChainID); err != nil {
				return fmt.Errorf(
					"block %d transaction %d authorization failed: %w",
					i,
					j,
					err,
				)
			}
		}
	}

	if _, _, err := c.calculateLedgerState(); err != nil {
		return fmt.Errorf("invalid ledger: %w", err)
	}

	return nil
}
