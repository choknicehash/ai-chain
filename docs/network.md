# AI Chain Network Configuration

## 1. Network Overview

AI Chain will use a multi-validator
network based on CometBFT.

The initial development Testnet will contain
four independent validator nodes.

Network Type: Local Development Testnet

Validator Count: 4

Network Status: Planning

## 2. Validator Nodes

| Node | Name | Role |
|---|---|---|
| Node 1 | ai-validator-1 | Validator |
| Node 2 | ai-validator-2 | Validator |
| Node 3 | ai-validator-3 | Validator |
| Node 4 | ai-validator-4 | Validator |

Each node must maintain its own
configuration and validator keys.

## 3. Peer-to-Peer Networking

CometBFT will provide peer-to-peer
communication between validator nodes.

Planned requirements:

- Configure persistent peers.
- Exchange blockchain data.
- Synchronize block height.
- Share consensus messages.
- Detect disconnected peers.
- Recover network connections.

Exact peer addresses will be configured
during local Testnet implementation.

## 4. Network Ports

Default CometBFT development ports:

- P2P: 26656
- RPC: 26657
- ABCI: 26658

Ports must be reviewed before deployment.

Do not expose RPC or administrative
interfaces publicly without security controls.

## 5. Network Synchronization

All validator nodes must:

- Connect to the same Testnet.
- Use the same Chain ID.
- Start from the same genesis configuration.
- Synchronize blockchain state.
- Reach consensus on block production.

## 6. Network Failure Testing

The Testnet must be tested for:

- Validator disconnection.
- Peer connection failure.
- Node restart.
- Network recovery.
- Block synchronization.
- Temporary validator downtime.

## 7. Security Requirements

- Use private development networks initially.
- Protect validator private keys.
- Restrict RPC access.
- Do not expose private keys or secrets.
- Use firewall rules where appropriate.
- Monitor peer connections.

## 8. Testnet Acceptance Criteria

The initial network will be considered
ready for testing when:

- All four validators can start.
- Validator nodes can connect.
- Blocks are produced successfully.
- Transactions are processed.
- Nodes remain synchronized.
- Network recovery tests pass.

## 9. Current Status

Status: Planning

This document defines the planned network
architecture for the AI Chain development Testnet.

No public Testnet is currently declared active.
