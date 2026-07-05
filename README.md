# gRPC-Web Crypto Dashboard (Next.js + Go + Envoy)

A small pet project demonstrating a real-time crypto dashboard with:

- Next.js frontend (SSR + live updates)
- Go gRPC backend
- Envoy as gRPC-Web proxy for browser compatibility
- Protobuf contract shared across frontend and backend

The dashboard loads initial data server-side via unary gRPC, then updates prices in the browser through server-streaming gRPC-Web.

## What This Project Demonstrates

- gRPC contract-first development with protobuf
- Browser gRPC via Envoy gRPC-Web translation
- Server-side rendering in Next.js powered by backend gRPC
- Streaming updates from backend to frontend
- Graceful backend shutdown handling (`SIGINT`/`SIGTERM`)
- Containerized local stack with Docker Compose

## Features

### Data + Transport

- Unary RPC for initial dashboard snapshot
- Server-streaming RPC for live updates
- Unary RPC for token detail page
- CoinGecko-backed data provider
- Provider-side throttling/cache to reduce API pressure
- Fallback behavior when upstream is unavailable or rate-limited

### UI

- Dashboard table with fixed-width columns (no width jumping)
- Sortable columns:
  - Coin
  - Price
  - 1h
  - 24h
  - 7d
  - 24h Volume
  - Market Cap
- Dynamic token page (`/token/[symbol]`)

### Runtime

- Multi-stage Docker images (optimized size)
- Next.js standalone output for smaller frontend runtime image
- Envoy routes browser gRPC-Web to backend gRPC (HTTP/2)

## Architecture

```text
Browser (Next.js UI)
   |
   | gRPC-Web
   v
Envoy (:8080)
   |
   | gRPC (HTTP/2)
   v
Go gRPC backend (:50051)
   |
   | REST (CoinGecko)
   v
CoinGecko API
```

## Repository Layout

- `frontend/` — Next.js app (SSR + streaming UI)
- `backend/` — Go gRPC server and CoinGecko provider
- `proto/` — protobuf definitions
- `envoy/` — Envoy config for gRPC-Web
- `docker-compose.yml` — local orchestration
- `buf.yaml`, `buf.gen.yaml` — protobuf generation config

## Requirements

- Docker + Docker Compose
- (Optional, for local non-Docker dev) Go 1.25+, Node 22+, Buf, protoc plugins

## Quick Start (Docker)

1. From repo root:

```bash
docker compose up -d --build
```

2. Open:

- Frontend: `http://localhost:3000`
- Envoy Admin: `http://localhost:9901`

3. Stop stack:

```bash
docker compose down
```

## Why Envoy Is Needed

Browsers do not speak native gRPC over HTTP/2 directly like backend clients do. Envoy bridges this by translating gRPC-Web from the browser into standard gRPC for the Go server.
