
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/choknicehash/ai-chain/internal/chain"
)

func main() {
	const filename = "chain.json"

	blockchain, err := chain.LoadFromFile(filename)

	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(os.Stderr, "Blockchain loading failed:", err)
			os.Exit(1)
		}

		fmt.Println("Creating new AI Chain...")
		blockchain = chain.New()
	} else {
		fmt.Println("Existing AI Chain loaded.")
	}

	if _, err := blockchain.AddBlock("AI Chain is running"); err != nil {
    fmt.Fprintln(os.Stderr, "Block creation failed:", err)
    os.Exit(1)
}

	if err := blockchain.SaveToFile(filename); err != nil {
		fmt.Fprintln(os.Stderr, "Blockchain saving failed:", err)
		os.Exit(1)
	}

	fmt.Println("Blockchain saved successfully.")

	output, err := json.MarshalIndent(blockchain, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "JSON encoding failed:", err)
		os.Exit(1)
	}

	fmt.Println(string(output))
}
