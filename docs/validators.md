# AI Chain Validator Configuration

## 1. Overview

AI Chain will use Proof of Stake (PoS)
with CometBFT as its consensus engine.

The initial development Testnet will contain
four validators.

## 2. Initial Validator Set

| Validator | Name | Status |
|---|---|---|
| Validator 1 | ai-validator-1 | Planned |
| Validator 2 | ai-validator-2 | Planned |
| Validator 3 | ai-validator-3 | Planned |
| Validator 4 | ai-validator-4 | Planned |

All validators are for local development
and testing only.

## 3. Validator Responsibilities

Each validator must:

- Participate in block consensus.
- Sign valid blocks.
- Maintain blockchain state.
- Verify transactions.
- Keep its node software running.
- Protect its private validator key.

## 4. Validator Keys

Each validator must have its own key pair.

Security requirements:

- Never share private validator keys.
- Never commit private keys to GitHub.
- Never reuse the same private key across validators.
- Store development keys locally.
- Back up keys securely.

## 5. Staking

The network will use Proof of Stake.

Planned staking features:

- Validator self-delegation
- Token delegation
- Unbonding
- Validator rewards
- Slashing rules

Exact staking parameters are TBD.

## 6. Testnet Requirements

Before launching the four-validator Testnet:

- Configure four independent validator nodes.
- Generate separate validator keys.
- Configure peer connections.
- Verify block production.
- Verify transaction processing.
- Test validator downtime.
- Test validator recovery.
- Verify network stability.

## 7. Security

- Use development keys only.
- Do not use real funds.
- Do not expose private keys.
- Restrict access to validator servers.
- Review validator configuration before launch.

## 8. Current Status

Status: Planning

This document describes the planned validator
configuration for the AI Chain development Testnet.

No production validator network is active.
