:::writing{variant="document" id="92641"}
# AI Chain Local Testnet

## 1. Overview

AI Chain will begin with a local
multi-validator development Testnet.

- Network Type: Local Development Testnet
- Consensus: Proof of Stake (PoS)
- Consensus Engine: CometBFT
- Blockchain Framework: Cosmos SDK
- Initial Validators: 4
- Native Token: AIC

Status: Planning

## 2. Testnet Objectives

The initial Testnet must demonstrate:

- Successful network initialization.
- Four validator nodes running.
- Peer-to-peer communication.
- Block production.
- Transaction processing.
- Blockchain state synchronization.
- Validator failure and recovery.

## 3. Validator Nodes

| Node | Name | Role |
|---|---|---|
| 1 | ai-validator-1 | Validator |
| 2 | ai-validator-2 | Validator |
| 3 | ai-validator-3 | Validator |
| 4 | ai-validator-4 | Validator |

Each validator must use its own
development key and configuration.

## 4. Initial Configuration

The following values must be confirmed
during implementation:

- Chain ID: TBD
- Genesis Time: TBD
- Block Time: TBD
- Base Denomination: uaic (proposed)
- Token Decimal Places: 6 (proposed)
- Initial Token Supply: TBD
- Validator Staking Amount: TBD

Do not assume proposed values are finalized.

## 5. Testnet Startup Sequence

Planned startup procedure:

1. Prepare the development environment.
2. Build the AI Chain application.
3. Initialize four validator nodes.
4. Generate separate validator keys.
5. Create and validate genesis configuration.
6. Configure peer connections.
7. Start all validator nodes.
8. Verify block production.
9. Submit test transactions.
10. Verify state synchronization.

## 6. Functional Tests

The following tests are required:

- Account creation.
- Token transfer.
- Balance verification.
- Transaction validation.
- Block production.
- Validator synchronization.
- Node restart.
- Network recovery.

## 7. Failure and Recovery Tests

Test the network under controlled conditions:

- Stop one validator.
- Restart the stopped validator.
- Verify synchronization.
- Test temporary peer disconnection.
- Confirm the network continues operating
  when consensus requirements are satisfied.

## 8. Security Requirements

- Use development keys only.
- Never commit private keys.
- Do not use real funds.
- Restrict RPC access.
- Keep development secrets outside Git.
- Do not expose the local Testnet publicly
  without additional security review.

## 9. Acceptance Criteria

The initial Testnet is ready for evaluation
when:

- All four validator nodes start successfully.
- Validators connect to the same network.
- Blocks are produced.
- Test transactions are processed.
- Node states remain synchronized.
- Failure and recovery tests pass.

## 10. Current Status

Status: Planning

This document describes the planned
AI Chain local development Testnet.

It does not indicate that a working
Testnet has already been launched.
:::
