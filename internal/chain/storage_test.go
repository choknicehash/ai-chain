
package chain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSaveAndLoadChain(t *testing.T) {
	c := New()
	mustAddBlock(t, c, "first transaction")
	mustAddBlock(t, c, "second transaction")

	filename := filepath.Join(t.TempDir(), "chain.json")

	if err := c.SaveToFile(filename); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadFromFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	if len(loaded.Blocks) != len(c.Blocks) {
		t.Fatal("block count does not match")
	}

	if err := loaded.Validate(); err != nil {
		t.Fatal(err)
	}

	for i := range c.Blocks {
		if loaded.Blocks[i].Hash != c.Blocks[i].Hash {
			t.Fatalf("block %d hash changed", i)
		}
	}
}

func TestLoadInvalidFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "invalid.json")

	if err := os.WriteFile(filename, []byte("invalid json"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadFromFile(filename); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestSaveRejectsInvalidChain(t *testing.T) {
	c := New()
	mustAddBlock(t, c, "original data")
	c.Blocks[1].Data = "tampered data"

	filename := filepath.Join(t.TempDir(), "invalid-chain.json")

	if err := c.SaveToFile(filename); err == nil {
		t.Fatal("expected invalid chain to be rejected")
	}

	if _, err := os.Stat(filename); !os.IsNotExist(err) {
		t.Fatal("invalid chain file should not be created")
	}
}

func TestLoadRejectsTamperedChain(t *testing.T) {
	c := New()
	mustAddBlock(t, c, "original data")
	c.Blocks[1].Data = "tampered data"

	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "tampered-chain.json")

	if err := os.WriteFile(filename, data, 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadFromFile(filename); err == nil {
		t.Fatal("expected tampered chain to be rejected")
	}
}

func TestLoadRejectsEmptyChain(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "empty-chain.json")

	if err := os.WriteFile(filename, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadFromFile(filename); err == nil {
		t.Fatal("expected empty chain to be rejected")
	}
}

func TestLoadRejectsRehashedGenesisTampering(t *testing.T) {
	c := New()

	c.Blocks[0].Data = "tampered genesis"
	c.Blocks[0].Hash = calculateHash(c.Blocks[0])

	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "tampered-genesis.json")

	if err := os.WriteFile(filename, data, 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadFromFile(filename); err == nil {
		t.Fatal("expected loader to reject rehashed genesis tampering")
	}
}

func TestSaveRejectsNilChain(t *testing.T) {
	var c *Chain

	if err := c.SaveToFile("nil-chain.json"); err == nil {
		t.Fatal("expected nil chain to be rejected")
	}
}

func TestSaveRejectsEmptyFilename(t *testing.T) {
	c := New()

	if err := c.SaveToFile(""); err == nil {
		t.Fatal("expected empty filename to be rejected")
	}
}

func TestLoadRejectsEmptyFilename(t *testing.T) {
	if _, err := LoadFromFile(""); err == nil {
		t.Fatal("expected empty filename to be rejected")
	}
}

func TestSaveAtomicallyReplacesExistingFile(t *testing.T) {
	dir := t.TempDir()
	filename := filepath.Join(dir, "chain.json")

	oldData := []byte("old chain data")
	if err := os.WriteFile(filename, oldData, 0600); err != nil {
		t.Fatal(err)
	}

	c := New()
	mustAddBlock(t, c, "replacement transaction")

	if err := c.SaveToFile(filename); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadFromFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	if len(loaded.Blocks) != len(c.Blocks) {
		t.Fatal("replacement chain block count does not match")
	}

	if loaded.Blocks[1].Data != "replacement transaction" {
		t.Fatal("replacement chain data does not match")
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].Name() != "chain.json" {
		t.Fatal("temporary file was not cleaned up")
	}
}

func TestSavePreservesExistingFileWhenChainIsInvalid(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "chain.json")
	oldData := []byte("existing valid file")

	if err := os.WriteFile(filename, oldData, 0600); err != nil {
		t.Fatal(err)
	}

	c := New()
	mustAddBlock(t, c, "original data")
	c.Blocks[1].Data = "tampered data"

	if err := c.SaveToFile(filename); err == nil {
		t.Fatal("expected invalid chain to be rejected")
	}

	got, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != string(oldData) {
		t.Fatal("existing file was changed after rejected save")
	}
}

func TestSaveUsesRestrictiveFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix file permission bits are not supported consistently on Windows")
	}

	filename := filepath.Join(t.TempDir(), "chain.json")
	c := New()

	if err := c.SaveToFile(filename); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	if got := info.Mode().Perm(); got != 0600 {
		t.Fatalf("expected file permissions 0600, got %04o", got)
	}
}
