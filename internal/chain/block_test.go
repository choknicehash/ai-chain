
package chain

import (
	"math"
	"testing"
)

func TestNewCreatesGenesisBlock(t *testing.T) {
	c := New()

	if len(c.Blocks) != 1 {
		t.Fatalf("expected 1 genesis block, got %d", len(c.Blocks))
	}
	if c.Blocks[0].Index != 0 {
		t.Fatalf("expected genesis index 0, got %d", c.Blocks[0].Index)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("new chain should be valid: %v", err)
	}
}
func TestAddBlockLinksAndValidates(t *testing.T) {
    c := New()

    first := mustAddBlock(t, c, "first transaction")
    second := mustAddBlock(t, c, "second transaction")

    if first.PreviousHash != c.Blocks[0].Hash {
        t.Fatal("first block does not link to genesis")
    }
    if second.PreviousHash != first.Hash {
        t.Fatal("second block does not link to first block")
    }
    if err := c.Validate(); err != nil {
        t.Fatalf("chain should be valid: %v", err)
    }
}

func TestValidateDetectsTampering(t *testing.T) {
	c := New()
	mustAddBlock(t, c, "original data")
	c.Blocks[1].Data = "tampered data"

	if err := c.Validate(); err == nil {
		t.Fatal("expected validation to detect tampering")
	}
}

func TestAddTransactionBlock(t *testing.T) {
	c := New()

	txs := []Transaction{
		{From: "Faucet", To: "Alice", Amount: 100},
		{From: "Alice", To: "Bob", Amount: 100},
		{From: "Bob", To: "Charlie", Amount: 50},
	}

	block, err := c.AddTransactionBlock(txs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(block.Transactions) != 3 {
		t.Fatalf("expected 3 transactions, got %d", len(block.Transactions))
	}

	if block.PreviousHash != c.Blocks[0].Hash {
		t.Fatal("transaction block does not link to genesis")
	}

	if err := c.Validate(); err != nil {
		t.Fatalf("chain should be valid: %v", err)
	}
}

func TestAddTransactionBlockRejectsInvalidTransactions(t *testing.T) {
	c := New()

	_, err := c.AddTransactionBlock([]Transaction{
		{From: "Alice", To: "Alice", Amount: 100},
	})

	if err == nil {
		t.Fatal("expected invalid transaction to be rejected")
	}

	if len(c.Blocks) != 1 {
		t.Fatal("invalid transaction should not add a block")
	}
}

func TestAddTransactionBlockRejectsEmptyList(t *testing.T) {
	c := New()

	_, err := c.AddTransactionBlock(nil)
	if err == nil {
		t.Fatal("expected empty transaction list to be rejected")
	}
}

func TestValidateDetectsTransactionTampering(t *testing.T) {
	c := New()

	_, err := c.AddTransactionBlock([]Transaction{
		{From: "Faucet", To: "Alice", Amount: 100},
		{From: "Alice", To: "Bob", Amount: 50},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	c.Blocks[1].Transactions[1].Amount = 999

	if err := c.Validate(); err == nil {
		t.Fatal("expected validation to detect transaction tampering")
	}
}

func TestValidateRejectsNilChain(t *testing.T) {
	var c *Chain

	if err := c.Validate(); err == nil {
		t.Fatal("expected nil chain to be rejected")
	}
}

func TestValidateRejectsEmptyChain(t *testing.T) {
	c := &Chain{}

	if err := c.Validate(); err == nil {
		t.Fatal("expected empty chain to be rejected")
	}
}

func TestValidateRejectsInsufficientBalance(t *testing.T) {
	c := New()
	mustAddBlock(t, c, "invalid ledger")

	c.Blocks[1].Transactions = []Transaction{
		{From: "Alice", To: "Bob", Amount: 10},
	}
	c.Blocks[1].Hash = calculateHash(c.Blocks[1])

	if err := c.Validate(); err == nil {
		t.Fatal("expected validation to reject insufficient balance")
	}
}
func mustAddBlock(t *testing.T, c *Chain, data string) Block {
    t.Helper()

    block, err := c.AddBlock(data)
    if err != nil {
        t.Fatalf("unexpected AddBlock error: %v", err)
    }

    return block
}
func TestAddBlockRejectsNilChain(t *testing.T) {
    var c *Chain

    if _, err := c.AddBlock("test"); err == nil {
        t.Fatal("expected nil chain to be rejected")
    }
}

func TestAddBlockRejectsEmptyChain(t *testing.T) {
    c := &Chain{}

    if _, err := c.AddBlock("test"); err == nil {
        t.Fatal("expected empty chain to be rejected")
    }
}

func TestNextBlockIndexRejectsOverflow(t *testing.T) {
	_, err := nextBlockIndex(math.MaxInt)

	if err == nil {
		t.Fatal("expected block index overflow to be rejected")
	}
}

func TestNextBlockIndexAtMaximumMinusOne(t *testing.T) {
	got, err := nextBlockIndex(math.MaxInt - 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != math.MaxInt {
		t.Fatalf("expected %d, got %d", math.MaxInt, got)
	}
}

func TestValidateDetectsGenesisTampering(t *testing.T) {
	c := New()

	c.Blocks[0].Data = "tampered genesis"

	if err := c.Validate(); err == nil {
		t.Fatal("expected validation to detect genesis tampering")
	}
}
func TestValidateRejectsRehashedGenesisTampering(t *testing.T) {
    c := New()

    c.Blocks[0].Data = "tampered genesis"
    c.Blocks[0].Hash = calculateHash(c.Blocks[0])

    if err := c.Validate(); err == nil {
        t.Fatal("expected validation to reject rehashed genesis tampering")
    }
}

func TestAddTransactionBlockCopiesTransactions(t *testing.T) {
	c := New()

	transactions := []Transaction{
		{From: "Faucet", To: "Alice", Amount: 100},
	}

	_, err := c.AddTransactionBlock(transactions)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// เปลี่ยนข้อมูลต้นฉบับหลังจากเพิ่ม Block แล้ว
	transactions[0].Amount = 999

	// ข้อมูลใน Block ต้องไม่เปลี่ยนตาม
	if c.Blocks[1].Transactions[0].Amount != 100 {
		t.Fatal("block transactions were changed through the original slice")
	}

	if err := c.Validate(); err != nil {
		t.Fatalf("chain should remain valid: %v", err)
	}
}
func TestAddTransactionBlockDoesNotModifyChainOnError(t *testing.T) {
	c := New()

	transactions := []Transaction{
		{From: "Faucet", To: "Alice", Amount: 100},
		{From: "Alice", To: "Bob", Amount: 200},
	}

	_, err := c.AddTransactionBlock(transactions)
	if err == nil {
		t.Fatal("expected insufficient balance error")
	}

	if len(c.Blocks) != 1 {
		t.Fatalf("expected chain to remain unchanged, got %d blocks", len(c.Blocks))
	}

	if err := c.Validate(); err != nil {
		t.Fatalf("chain should remain valid: %v", err)
	}
}

func TestAddBlockDoesNotModifyInvalidChain(t *testing.T) {
	c := New()

	// ทำให้ Genesis Block ไม่ถูกต้อง
	c.Blocks[0].Data = "tampered genesis"
	originalData := c.Blocks[0].Data
	originalHash := c.Blocks[0].Hash

	_, err := c.AddBlock("new block")
	if err == nil {
		t.Fatal("expected invalid chain to be rejected")
	}

	if len(c.Blocks) != 1 {
		t.Fatalf("expected chain to remain unchanged, got %d blocks", len(c.Blocks))
	}

	if c.Blocks[0].Data != originalData {
		t.Fatal("chain data was modified")
	}

	if c.Blocks[0].Hash != originalHash {
		t.Fatal("chain hash was modified")
	}
}
func TestAddTransactionBlockDoesNotModifyInvalidChain(t *testing.T) {
	c := New()

	// ทำให้ Genesis Block ไม่ถูกต้อง
	c.Blocks[0].Data = "tampered genesis"
	originalData := c.Blocks[0].Data
	originalHash := c.Blocks[0].Hash

	transactions := []Transaction{
		{From: "Faucet", To: "Alice", Amount: 100},
	}

	_, err := c.AddTransactionBlock(transactions)
	if err == nil {
		t.Fatal("expected invalid chain to be rejected")
	}

	if len(c.Blocks) != 1 {
		t.Fatalf("expected chain to remain unchanged, got %d blocks", len(c.Blocks))
	}

	if c.Blocks[0].Data != originalData {
		t.Fatal("chain data was modified")
	}

	if c.Blocks[0].Hash != originalHash {
		t.Fatal("chain hash was modified")
	}
}

func TestAddTransactionBlockReturnedBlockCannotModifyChain(t *testing.T) {
	c := New()

	block, err := c.AddTransactionBlock([]Transaction{
		{From: "Faucet", To: "Alice", Amount: 100},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// ทดลองแก้ Transaction ผ่าน Block ที่ฟังก์ชันส่งกลับ
	block.Transactions[0].Amount = 999

	// ข้อมูลใน Chain ต้องไม่เปลี่ยน
	if c.Blocks[1].Transactions[0].Amount != 100 {
		t.Fatal("returned block modified transactions in the chain")
	}

	// Chain ต้องยังตรวจสอบผ่าน
	if err := c.Validate(); err != nil {
		t.Fatalf("chain should remain valid: %v", err)
	}
}
