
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
	Index             int               `json:"index"`
	Timestamp         time.Time         `json:"timestamp"`
	Data              string            `json:"data"`
	GenesisAllocations map[string]uint64 `json:"genesis_allocations,omitempty"`
	Transactions      []Transaction     `json:"transactions,omitempty"`
	PreviousHash      string            `json:"previous_hash"`
	Hash              string            `json:"hash"`
}

type Chain struct {
	Blocks []Block `json:"blocks"`
}

// New creates a chain with no initial coin allocation.
func New() *Chain {
	c, _ := NewWithAllocations(nil)
	return c
}

// NewWithAllocations creates a chain and assigns initial balances in genesis.
func NewWithAllocations(allocations map[string]uint64) (*Chain, error) {
	copied := make(map[string]uint64, len(allocations))

	for address, amount := range allocations {
		if address == "" || address != trimSpace(address) {
			return nil, fmt.Errorf("invalid genesis allocation address")
		}
		if amount == 0 {
			return nil, fmt.Errorf("genesis allocation must be greater than zero")
		}
		copied[address] = amount
	}

	if len(copied) == 0 {
		copied = nil
	}

	genesis := Block{
		Index:              0,
		Timestamp:          time.Unix(0, 0).UTC(),
		Data:               "AI Chain Genesis",
		GenesisAllocations: copied,
	}
	genesis.Hash = calculateHash(genesis)

	return &Chain{Blocks: []Block{genesis}}, nil
}

func trimSpace(value string) string {
	start := 0
	for start < len(value) && isSpace(value[start]) {
		start++
	}
	end := len(value)
	for end > start && isSpace(value[end-1]) {
		end--
	}
	return value[start:end]
}

func isSpace(value byte) bool {
	return value == ' ' || value == '\t' || value == '\n' || value == '\r'
}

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
	index, err := nextBlockIndex(previous.Index)
	if err != nil {
		return Block{}, err
	}

	block := Block{
		Index:        index,
		Timestamp:    time.Now().UTC(),
		Data:         data,
		PreviousHash: previous.Hash,
	}
	block.Hash = calculateHash(block)
	c.Blocks = append(c.Blocks, block)
	return block, nil
}

func (c *Chain) AddTransactionBlock(transactions []Transaction) (Block, error) {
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
		if err := tx.VerifyAuthorization(); err != nil {
			return Block{}, fmt.Errorf("transaction %d authorization failed: %w", i, err)
		}
		if balances[tx.From] < tx.Amount {
			return Block{}, fmt.Errorf("transaction %d: insufficient balance for %s", i, tx.From)
		}
		balances[tx.From] -= tx.Amount

		if math.MaxUint64-balances[tx.To] < tx.Amount {
			return Block{}, fmt.Errorf("transaction %d: balance overflow for %s", i, tx.To)
		}
		balances[tx.To] += tx.Amount
	}

	previous := c.Blocks[len(c.Blocks)-1]
	index, err := nextBlockIndex(previous.Index)
	if err != nil {
		return Block{}, err
	}

	block := Block{
		Index:        index,
		Timestamp:    time.Now().UTC(),
		Data:         "Transaction block",
		Transactions: append([]Transaction(nil), transactions...),
		PreviousHash: previous.Hash,
	}
	block.Hash = calculateHash(block)
	c.Blocks = append(c.Blocks, block)

	result := block
	result.Transactions = append([]Transaction(nil), block.Transactions...)
	return result, nil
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

		if i == 0 {
			if block.Index != 0 ||
				block.PreviousHash != "" ||
				!block.Timestamp.Equal(time.Unix(0, 0).UTC()) ||
				block.Data != "AI Chain Genesis" ||
				len(block.Transactions) != 0 {
				return fmt.Errorf("invalid genesis block")
			}

			for address, amount := range block.GenesisAllocations {
				if address == "" || address != trimSpace(address) || amount == 0 {
					return fmt.Errorf("invalid genesis allocation")
				}
			}
			continue
		}

		if len(block.GenesisAllocations) != 0 {
			return fmt.Errorf("genesis allocations are only allowed in block zero")
		}

		previous := c.Blocks[i-1]
		expectedIndex, err := nextBlockIndex(previous.Index)
		if err != nil {
			return fmt.Errorf("block %d has an invalid index: %w", i, err)
		}
		if block.Index != expectedIndex {
			return fmt.Errorf("block %d has an invalid index", i)
		}
		if block.PreviousHash != previous.Hash {
			return fmt.Errorf("block %d does not link to the previous block", i)
		}

		for j, tx := range block.Transactions {
			if err := tx.VerifyAuthorization(); err != nil {
				return fmt.Errorf("block %d transaction %d authorization failed: %w", i, j, err)
			}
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

	if len(block.GenesisAllocations) > 0 {
		allocationsJSON, _ := json.Marshal(block.GenesisAllocations)
		payload += "|genesis_allocations:" + string(allocationsJSON)
	}
	if len(block.Transactions) > 0 {
		transactionsJSON, _ := json.Marshal(block.Transactions)
		payload += "|transactions:" + string(transactionsJSON)
	}

	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}
