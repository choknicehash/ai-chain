# AI Chain Migration Plan

## 1. Purpose

This document defines the migration
strategy from the existing Go prototype
to the Cosmos SDK and CometBFT
blockchain architecture.

The migration must be incremental,
testable, and reversible.

## 2. Current Prototype

The existing prototype contains:

- Ed25519 key generation and signatures.
- Custom account address format.
- Signed transactions.
- Transaction nonce validation.
- Balance and supply validation.
- Block hash validation.
- JSON-based blockchain storage.
- Automated Go tests.

Current Go version: 1.23.0

Current status: Development Prototype

## 3. Target Architecture

The target architecture will use:

- Cosmos SDK as the blockchain framework.
- CometBFT as the consensus engine.
- Proof of Stake validator mechanism.
- AIC as the native token.
- EVM compatibility as a planned feature.

The initial network target is a
four-validator local development Testnet.

## 4. Migration Principles

- Preserve the existing prototype.
- Do not delete working prototype code.
- Do not replace multiple systems at once.
- Introduce new components incrementally.
- Test every migration stage.
- Keep the existing CI checks working.
- Avoid production or real-fund usage.

## 5. Component Migration Strategy

| Existing Component | Migration Strategy |
|---|---|
| Key Generation | Review and map to Cosmos account keys |
| Account Address | Adopt Cosmos address conventions |
| Transactions | Map to Cosmos SDK transaction model |
| Nonce | Use account sequence mechanism |
| Balance | Use Cosmos SDK bank module |
| Supply | Use bank and genesis configuration |
| Block Structure | Use CometBFT block lifecycle |
| Consensus | Implement through CometBFT |
| JSON Storage | Retain as prototype reference |

## 6. New Components

The new implementation is expected
to introduce:

- Cosmos SDK application.
- CometBFT integration.
- Account and bank modules.
- Staking module.
- Governance module.
- Genesis configuration.
- Validator configuration.
- Local multi-validator testnet.

EVM compatibility and AI-specific modules
will be developed in later stages.

## 7. Dependency Compatibility

The exact versions of the following
components must be researched and
confirmed before implementation:

- Go
- Cosmos SDK
- CometBFT
- EVM compatibility framework

Do not add dependencies until
their compatibility is verified.

## 8. Migration Stages

### Stage 1: Preparation

- Review the existing code.
- Document current functionality.
- Confirm compatible dependency versions.
- Define the new project structure.

### Stage 2: Core Blockchain

- Initialize the Cosmos SDK application.
- Integrate CometBFT.
- Configure accounts and bank.
- Configure genesis.

### Stage 3: Local Testnet

- Create four validator nodes.
- Configure peer connections.
- Verify block production.
- Test transactions and synchronization.

### Stage 4: Advanced Features

- Add EVM compatibility.
- Develop AI Engine.
- Develop AI Oracle.
- Develop AI Agent modules.

### Stage 5: Security and Testing

- Run automated tests.
- Perform integration tests.
- Review security.
- Test validator failure and recovery.

## 9. Completion Criteria

Migration is considered successful
when the new blockchain can:

- Start successfully.
- Produce blocks through CometBFT.
- Process account transactions.
- Maintain balances through Cosmos SDK.
- Run a four-validator local Testnet.
- Pass required automated tests.

## 10. Current Status

Status: Planning

No Cosmos SDK or CometBFT migration
has been completed yet.

The existing Go prototype must remain
available until the new implementation
has been tested and verified.
