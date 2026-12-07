
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/choknicehash/ai-chain/internal/chain"
)

func loadOrCreateChain(filename string) (*chain.Chain, bool, error) {
	blockchain, err := chain.LoadFromFile(filename)
	if err == nil {
		return blockchain, false, nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		return nil, false, fmt.Errorf("blockchain loading failed: %w", err)
	}

	return chain.New(), true, nil
}

func main() {
	const filename = "chain.json"

	blockchain, created, err := loadOrCreateChain(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if created {
		fmt.Println("Creating new AI Chain...")
	} else {
		fmt.Println("Existing AI Chain loaded.")
	}

	if err := blockchain.SaveToFile(filename); err != nil {
		fmt.Fprintln(os.Stderr, "Blockchain saving failed:", err)
		os.Exit(1)
	}

	output, err := json.MarshalIndent(blockchain, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "JSON encoding failed:", err)
		os.Exit(1)
	}

	fmt.Println(string(output))
}
