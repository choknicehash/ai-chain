
package main

import (
	"os"
	"path/filepath"
	"testing"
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

func TestLoadOrCreateChainRejectsCorruptExistingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "chain.json")
	original := []byte("{ invalid blockchain data")

	if err := os.WriteFile(filename, original, 0600); err != nil {
		t.Fatal(err)
	}

	blockchain, created, err := loadOrCreateChain(filename)

	if err == nil {
		t.Fatal("expected an error for corrupt blockchain data")
	}

	if created {
		t.Fatal("must not create a new chain over a corrupt file")
	}

	if blockchain != nil {
		t.Fatal("expected no blockchain to be returned")
	}

	after, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	if string(after) != string(original) {
		t.Fatal("corrupt file was unexpectedly modified")
	}
}
