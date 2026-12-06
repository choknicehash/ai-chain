
package chain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"time"
)

type Block struct {
	Index        int           `json:"index"`
	Timestamp    time.Time     `json:"timestamp"`
	Data         string        `json:"data"`
	Transactions []Transaction `json:"transactions,omitempty"`
	PreviousHash string        `json:"previous_hash"`
	Hash         string        `json:"hash"`
}

type Chain struct {
	Blocks []Block `json:"blocks"`
}

func New() *Chain {
	c := &Chain{}

	genesis := Block{
		Index:     0,
		Timestamp: time.Unix(0, 0).UTC(),
		Data:      "AI Chain Genesis",
	}

	genesis.Hash = calculateHash(genesis)
	c.Blocks = append(c.Blocks, genesis)

	return c
}

// nextBlockIndex prevents integer overflow.
func nextBlockIndex(previous int) (int, error) {
	if previous == math.MaxInt {
		return 0, fmt.Errorf("block index overflow")
	}

	return previous + 1, nil
}

func (c *Chain) AddBlock(data string) (Block, error) {
	if c == nil || len(c.Blocks) == 0 {
		return Block{}, fmt.Errorf("chain has no genesis block")
	}

	if err := c.Validate(); err != nil {
		return Block{}, fmt.Errorf("invalid chain: %w", err)
	}

	previous := c.Blocks[len(c.Blocks)-1]

	nextIndex, err := nextBlockIndex(previous.Index)
	if err != nil {
		return Block{}, err
	}

	block := Block{
		Index:        nextIndex,
		Timestamp:    time.Now().UTC(),
		Data:         data,
		PreviousHash: previous.Hash,
	}

	block.Hash = calculateHash(block)
	c.Blocks = append(c.Blocks, block)

	return block, nil
}

func (c *Chain) AddTransactionBlock(
	transactions []Transaction,
) (Block, error) {
	if c == nil || len(c.Blocks) == 0 {
		return Block{}, fmt.Errorf("chain has no genesis block")
	}

	if len(transactions) == 0 {
		return Block{}, fmt.Errorf("transaction list cannot be empty")
	}

	if err := c.Validate(); err != nil {
		return Block{}, fmt.Errorf("invalid chain: %w", err)
	}

	balances, err := c.calculateBalances()
	if err != nil {
		return Block{}, fmt.Errorf("cannot calculate balances: %w", err)
	}

	for i, tx := range transactions {
		if err := tx.Validate(); err != nil {
			return Block{}, fmt.Errorf(
				"transaction %d is invalid: %w",
				i,
				err,
			)
		}

		if tx.From != "Faucet" {
			if balances[tx.From] < tx.Amount {
				return Block{}, fmt.Errorf(
					"transaction %d: insufficient balance for %s",
					i,
					tx.From,
				)
			}

			balances[tx.From] -= tx.Amount
		}

		if math.MaxUint64-balances[tx.To] < tx.Amount {
			return Block{}, fmt.Errorf(
				"transaction %d: balance overflow for %s",
				i,
				tx.To,
			)
		}

		balances[tx.To] += tx.Amount
	}

	previous := c.Blocks[len(c.Blocks)-1]

	nextIndex, err := nextBlockIndex(previous.Index)
	if err != nil {
		return Block{}, err
	}

	block := Block{
		Index:        nextIndex,
		Timestamp:    time.Now().UTC(),
		Data:         "Transaction block",
		Transactions: append([]Transaction(nil), transactions...),
		PreviousHash: previous.Hash,
	}

	block.Hash = calculateHash(block)
	c.Blocks = append(c.Blocks, block)

returnedBlock := block
returnedBlock.Transactions = append([]Transaction(nil), block.Transactions...)

return returnedBlock, nil
}

func (c *Chain) Validate() error {
	if c == nil {
		return fmt.Errorf("chain is nil")
	}

	if len(c.Blocks) == 0 {
		return fmt.Errorf("chain has no genesis block")
	}

	for i, block := range c.Blocks {
		if block.Hash != calculateHash(block) {
			return fmt.Errorf("block %d has an invalid hash", i)
		}

		for j, tx := range block.Transactions {
			if err := tx.Validate(); err != nil {
				return fmt.Errorf(
					"block %d transaction %d is invalid: %w",
					i,
					j,
					err,
				)
			}
		}

		if i == 0 {
    expectedTimestamp := time.Unix(0, 0).UTC()

    if block.Index != 0 ||
        block.PreviousHash != "" ||
        block.Timestamp.IsZero() ||
        !block.Timestamp.Equal(expectedTimestamp) ||
        block.Data != "AI Chain Genesis" ||
        len(block.Transactions) != 0 {
        return fmt.Errorf("invalid genesis block")
    }

    continue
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
	}

	if _, err := c.calculateBalances(); err != nil {
		return fmt.Errorf("invalid ledger: %w", err)
	}

	return nil
}

func calculateHash(block Block) string {
	payload := fmt.Sprintf(
		"%d|%s|%s|%s",
		block.Index,
		block.Timestamp.UTC().Format(time.RFC3339Nano),
		block.Data,
		block.PreviousHash,
	)

	if len(block.Transactions) > 0 {
		transactionsJSON, _ := json.Marshal(block.Transactions)
		payload += "|transactions:" + string(transactionsJSON)
	}

	sum := sha256.Sum256([]byte(payload))

	return hex.EncodeToString(sum[:])
}
