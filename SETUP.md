# CoinWatch — Setup Guide

## Prerequisites

- Go 1.21+
- Node.js 18+
- Homebrew (macOS)

## Quick Start

### 1. Start PostgreSQL (via Homebrew)

```bash
brew install postgresql@16
brew services start postgresql@16

# Create database and user
psql postgres -c "CREATE USER coinwatch WITH PASSWORD 'coinwatch';"
psql postgres -c "CREATE DATABASE coinwatch OWNER coinwatch;"
```

### 2. Start Redis

```bash
brew services start redis
```

### 3. Start the backend

```bash
cd backend
cp ../.env.example .env   # edit if needed
go run ./cmd/server
```

Expected output:
```
[main] Redis connected
[main] PostgreSQL connected and migrated
[dispatcher] started
[priceWorker 0] started
...
[binance] connected to stream
[main] server listening on :8080
```

### 4. Start the frontend

```bash
cd frontend
npm run dev
```

Open http://localhost:3000

---

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/api/prices` | All 10 coin prices (from Redis) |
| GET | `/api/history/:symbol` | 24h price history (from PostgreSQL) |
| GET | `/api/alerts` | Last 50 price alerts |
| GET | `/api/stats` | Top gainer/loser |
| GET | `/ws` | WebSocket stream |

### WebSocket message format

```json
{"type": "price", "data": {...}}
{"type": "alert", "data": {...}}
{"type": "stats", "data": {...}}
```

---

## Architecture

```
Binance WS → ingestChan(10000)
  ↓
Dispatcher (non-blocking fan-out)
  ├─ priceChan   → 10x priceWorker  → Redis SET + PUBLISH
  ├─ alertChan   →  5x alertWorker  → >5% move → PUBLISH + LPUSH
  └─ historyChan →  3x historyWorker → pgx CopyFrom batch

statsWorker (10s ticker) → Redis → PUBLISH
WS handler → Redis Pub/Sub → broadcast to browsers
```

Key design: `select/default` in dispatcher means a slow downstream never blocks Binance ingest.

---

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Backend port |
| `DATABASE_URL` | `postgres://coinwatch:coinwatch@localhost:5432/coinwatch` | PostgreSQL DSN |
| `REDIS_URL` | `redis://localhost:6379` | Redis URL |
| `CORS_ORIGIN` | `http://localhost:3000` | Allowed CORS origin |

---

## Deploy to Railway

1. Push to GitHub
2. Create a new Railway project
3. Add **PostgreSQL** and **Redis** plugins from the Railway dashboard
4. Set environment variables (Railway auto-injects `DATABASE_URL` and `REDIS_URL` for its plugins)
5. Deploy the `backend/` directory — Railway auto-detects the Dockerfile
6. Deploy the `frontend/` directory as a separate service, set `NEXT_PUBLIC_API_URL` and `NEXT_PUBLIC_WS_URL` to the backend's Railway URL
