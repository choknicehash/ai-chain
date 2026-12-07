
# AI Chain

AI Chain is an independent Layer 1 blockchain prototype written in Go.

## Features

- Ed25519 public-key cryptography
- Signed transactions
- Chain ID protection
- Transaction nonce and replay protection
- Genesis allocation validation
- Balance and supply validation
- Block hash and chain-link validation
- JSON blockchain storage
- Encrypted wallet support
- Automated tests and race detection

## Requirements

- Go 1.23 or later
- Git

## Getting Started

Clone the repository:

```bash
git clone https://github.com/choknicehash/ai-chain.git
cd ai-chain
```

Run the project:

```bash
go run ./cmd/aichain
```

Run tests:

```bash
go test ./...
```

Run Go vet:

```bash
go vet ./...
```

Run race detection:

```bash
go test -race ./...
```

Build:

```bash
go build ./...
```

## Data Storage

The application stores blockchain data in `chain.json` in the current working directory.

Keep a secure backup of this file.

## Security Notes

AI Chain is currently a development prototype.

It has not yet been audited and should not be used to store real funds or process production transactions.

Consensus, peer-to-peer networking, and production deployment security require further development.

## License

No license has been specified yet.
