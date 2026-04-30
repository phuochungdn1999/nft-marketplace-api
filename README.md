# NFT Marketplace API

[![CI/CD](https://github.com/phuochungdn1999/nft-marketplace-api/actions/workflows/ci.yml/badge.svg)](https://github.com/phuochungdn1999/nft-marketplace-api/actions/workflows/ci.yml)


Production-shaped Go REST API for an NFT marketplace. Wallet-signature login (no passwords), JWT sessions, listings + offers, Postgres.

## Highlights
- **Sign-in with Ethereum** (EIP-191): server issues a nonce, user signs, server verifies recovered address matches claimed wallet.
- **JWT sessions** with HS256, 24h expiry, refresh on use.
- **Idempotent listing creation** via `Idempotency-Key` header.
- **Postgres** with `golang-migrate` migrations.
- **Tested**: `go test ./...` covers signature verification + handler happy paths.

## Stack
Go 1.22 · chi router · jackc/pgx · ethereum/go-ethereum (sig recovery) · golang-jwt · testify

## Run
```bash
docker compose up -d postgres
make migrate
make run        # :8080
make test
```

## Endpoints
| Method | Path                   | Auth | Purpose                  |
|--------|------------------------|------|--------------------------|
| GET    | /v1/auth/nonce         | -    | Get nonce for wallet     |
| POST   | /v1/auth/verify        | -    | Submit signed nonce → JWT|
| GET    | /v1/listings           | -    | Browse listings          |
| POST   | /v1/listings           | JWT  | Create listing           |
| POST   | /v1/listings/:id/offers| JWT  | Make an offer            |
| GET    | /v1/me                 | JWT  | Current user             |
