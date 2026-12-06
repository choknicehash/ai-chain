
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/choknicehash/ai-chain/internal/chain"
)

func main() {
	blockchain := chain.New()

	blockchain.AddBlock("AI Chain is running")

	if err := blockchain.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, "Blockchain validation failed:", err)
		os.Exit(1)
	}

	output, err := json.MarshalIndent(blockchain, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "JSON encoding failed:", err)
		os.Exit(1)
	}

	fmt.Println(string(output))
}
