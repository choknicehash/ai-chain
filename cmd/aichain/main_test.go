
package main

import (
	"path/filepath"
	"testing"

	"github.com/choknicehash/ai-chain/internal/chain"
)

func TestLoadOrCreateChainPreservesExistingBlocks(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "chain.json")

	first, created, err := loadOrCreateChain(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("expected a new chain to be created")
	}

	if _, err := first.AddBlock("existing block"); err != nil {
		t.Fatal(err)
	}

	if err := first.SaveToFile(filename); err != nil {
		t.Fatal(err)
	}

	second, created, err := loadOrCreateChain(filename)
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("expected the existing chain to be loaded")
	}

	if len(second.Blocks) != len(first.Blocks) {
		t.Fatalf(
			"block count changed: got %d, want %d",
			len(second.Blocks),
			len(first.Blocks),
		)
	}

	for i := range first.Blocks {
		if second.Blocks[i].Hash != first.Blocks[i].Hash {
			t.Fatalf("block %d changed after reloading", i)
		}
	}
}

