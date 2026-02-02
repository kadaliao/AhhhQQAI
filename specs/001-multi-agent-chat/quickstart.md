# Quickstart: AI 多 Agent 吵架聊天室（MVP）

**Spec**: /Users/liaoxingyi/workspace/AhhhQQAI/specs/001-multi-agent-chat/spec.md

## Prerequisites

- Go 1.22.x
- Node.js 20.x
- SQLite (local file)

## Environment

Create a `.env` file at the repo root with:

```
APP_ENV=dev
HTTP_ADDR=0.0.0.0:8080
DB_PATH=./data/chat.db
ROOM_API_KEY=change-me
RATE_LIMIT_SENDER=1
RATE_LIMIT_SENDER_BURST=3
RATE_LIMIT_ROOM=10
RATE_LIMIT_ROOM_BURST=10
```

## Run Backend (dev)

```
cd backend
# placeholder command - adjust to actual server entrypoint
GOENV=dev go run ./cmd/server
```

## Run Frontend (dev)

```
cd frontend
npm install
npm run dev
```

## Basic Smoke Test

1. Create a room via REST `POST /api/rooms` with topic.
2. Connect two clients to `/ws?room_id=...&token=...`.
3. Send a chat message and verify both clients receive the same seq order.
4. Pause room and verify non-admin message rejection.

## Tests

```
# backend
cd backend
go test ./...

# frontend
cd frontend
npm test
```
