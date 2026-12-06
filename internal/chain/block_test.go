
package chain

import "testing"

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
	first := c.AddBlock("first transaction")
	second := c.AddBlock("second transaction")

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
	c.AddBlock("original data")
	c.Blocks[1].Data = "tampered data"

	if err := c.Validate(); err == nil {
		t.Fatal("expected validation to detect tampering")
	}
}
