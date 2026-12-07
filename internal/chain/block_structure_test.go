
package chain

import "testing"

func TestValidateRejectsReindexedBlockWithRecalculatedHash(t *testing.T) {
	c := New()

	if _, err := c.AddBlock("first"); err != nil {
		t.Fatal(err)
	}

	c.Blocks[1].Index = 5
	c.Blocks[1].Hash = calculateHash(c.Blocks[1])

	if err := c.Validate(); err == nil {
		t.Fatal("chain should reject a block with an invalid index")
	}
}
func TestValidateRejectsBlockTimestampBeforePrevious(t *testing.T) {
	c := New()

	if _, err := c.AddBlock("first"); err != nil {
		t.Fatal(err)
	}

	c.Blocks[1].Timestamp = c.Blocks[0].Timestamp.Add(-1)
	c.Blocks[1].Hash = calculateHash(c.Blocks[1])

	if err := c.Validate(); err == nil {
		t.Fatal("chain should reject a block timestamp before the previous block")
	}
}
func TestValidateAcceptsEqualBlockTimestamps(t *testing.T) {
	c := New()

	if _, err := c.AddBlock("first"); err != nil {
		t.Fatal(err)
	}

	c.Blocks[1].Timestamp = c.Blocks[0].Timestamp
	c.Blocks[1].Hash = calculateHash(c.Blocks[1])

	if err := c.Validate(); err != nil {
		t.Fatalf("chain should accept equal consecutive timestamps: %v", err)
	}
}
