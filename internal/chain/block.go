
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
	Index              int               `json:"index"`
	Timestamp          time.Time         `json:"timestamp"`
	Data               string            `json:"data"`
	ChainID            string            `json:"chain_id"`
	GenesisAllocations map[string]uint64 `json:"genesis_allocations,omitempty"`
	Transactions       []Transaction     `json:"transactions,omitempty"`
	PreviousHash       string            `json:"previous_hash"`
	Hash               string            `json:"hash"`
}

type Chain struct {
	ChainID string  `json:"chain_id"`
	Blocks  []Block `json:"blocks"`
}

func New() *Chain {
	c, _ := NewWithChainID(DefaultChainID, nil)
	return c
}

func NewWithAllocations(
	allocations map[string]uint64,
) (*Chain, error) {
	return NewWithChainID(DefaultChainID, allocations)
}

// NewWithChainID creates a chain with a specific network identity.
func NewWithChainID(
	chainID string,
	allocations map[string]uint64,
) (*Chain, error) {
	if err := validateChainID(chainID); err != nil {
		return nil, err
	}

	copied := make(map[string]uint64, len(allocations))

	for address, amount := range allocations {
		copied[address] = amount
	}

	if err := validateGenesisAllocations(copied); err != nil {
		return nil, err
	}

	if len(copied) == 0 {
		copied = nil
	}

	genesis := Block{
		Index:              0,
		Timestamp:          time.Unix(0, 0).UTC(),
		Data:               "AI Chain Genesis",
		ChainID:            chainID,
		GenesisAllocations: copied,
	}
	genesis.Hash = calculateHash(genesis)

	return &Chain{
		ChainID: chainID,
		Blocks:  []Block{genesis},
	}, nil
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
	return value == ' ' || value == '\t' ||
		value == '\n' || value == '\r'
}

func nextBlockIndex(previous int) (int, error) {
	if previous == math.MaxInt {
		return 0, fmt.Errorf("block index overflow")
	}
	return previous + 1, nil
}

// cloneTransactions creates independent copies of transaction byte slices.
func cloneTransactions(transactions []Transaction) []Transaction {
	if transactions == nil {
		return nil
	}

	cloned := make([]Transaction, len(transactions))
	for i, tx := range transactions {
		cloned[i] = tx
		cloned[i].PublicKey = append([]byte(nil), tx.PublicKey...)
		cloned[i].Signature = append([]byte(nil), tx.Signature...)
	}

	return cloned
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
		Timestamp: nextBlockTimestamp(previous.Timestamp),
		Data:         data,
		ChainID:      c.ChainID,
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

	balances, nonces, err := c.calculateLedgerState()
	if err != nil {
		return Block{}, fmt.Errorf("cannot calculate ledger state: %w", err)
	}

	for i, tx := range transactions {
		if err := applyTransaction(
			tx,
			balances,
			nonces,
			c.ChainID,
		); err != nil {
			return Block{}, fmt.Errorf("transaction %d: %w", i, err)
		}
	}

	previous := c.Blocks[len(c.Blocks)-1]

	index, err := nextBlockIndex(previous.Index)
	if err != nil {
		return Block{}, err
	}

	block := Block{
		Index:        index,
		Timestamp: nextBlockTimestamp(previous.Timestamp),
		Data:         "Transaction block",
		ChainID:      c.ChainID,
		Transactions: cloneTransactions(transactions),
		PreviousHash: previous.Hash,
	}

	block.Hash = calculateHash(block)
	c.Blocks = append(c.Blocks, block)

	result := block
	result.Transactions = cloneTransactions(block.Transactions)

	return result, nil
}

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

func calculateHash(block Block) string {
	payload := struct {
		Index              int               `json:"index"`
		Timestamp          time.Time         `json:"timestamp"`
		Data               string            `json:"data"`
		ChainID            string            `json:"chain_id"`
		GenesisAllocations map[string]uint64 `json:"genesis_allocations,omitempty"`
		Transactions       []Transaction     `json:"transactions,omitempty"`
		PreviousHash       string            `json:"previous_hash"`
	}{
		Index:              block.Index,
		Timestamp:          block.Timestamp.UTC(),
		Data:               block.Data,
		ChainID:            block.ChainID,
		GenesisAllocations: block.GenesisAllocations,
		Transactions:       block.Transactions,
		PreviousHash:       block.PreviousHash,
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		panic(fmt.Sprintf("cannot encode block hash payload: %v", err))
	}

	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

func nextBlockTimestamp(previous time.Time) time.Time {
	timestamp := time.Now().UTC()
	if timestamp.Before(previous) {
		return previous
	}
	return timestamp
}
