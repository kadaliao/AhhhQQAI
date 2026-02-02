# Phase 0 Research: AI 多 Agent 吵架聊天室（MVP）

**Date**: 2026-02-02  
**Spec**: /Users/liaoxingyi/workspace/AhhhQQAI/specs/001-multi-agent-chat/spec.md

## Decisions

### 1) Backend language/runtime
- **Decision**: Go 1.22.x
- **Rationale**: Strong concurrency model for WebSocket fanout; stable standard
  library; low runtime overhead for single-node MVP.
- **Alternatives considered**: Node.js, Python, Rust

### 2) HTTP routing and WebSocket transport
- **Decision**: net/http + chi router + gorilla/websocket
- **Rationale**: Minimal, mature dependencies with predictable behavior; easy
  integration with WebSocket upgrades and middleware.
- **Alternatives considered**: Gin, Fiber, Echo, stdlib only

### 3) Local persistence
- **Decision**: SQLite via modernc.org/sqlite (pure Go driver)
- **Rationale**: Local single-node storage without external services; avoids
  CGO requirements and simplifies deployment.
- **Alternatives considered**: mattn/go-sqlite3, embedded key-value store

### 4) Frontend stack and UI approach
- **Decision**: React + Vite + Tailwind CSS + Radix UI
- **Rationale**: Fast iteration for UI, consistent component primitives, and
  modern visual styling to meet “现代、好看” requirement.
- **Alternatives considered**: Vue, Svelte, vanilla web components

### 5) Testing strategy
- **Decision**: go test + testify (backend); Vitest + Playwright (frontend);
  k6 for load validation
- **Rationale**: Covers unit, integration/contract, and performance budgets;
  aligns with constitution testing requirements.
- **Alternatives considered**: Ginkgo, Cypress-only UI tests

### 6) Performance budgets
- **Decision**: p95 broadcast latency <= 200ms at 200 concurrent participants;
  99% broadcast success under 10 msg/sec room cap
- **Rationale**: Directly supports “不会刷爆服务器” and stable real-time
  discussion goals while remaining realistic for MVP.
- **Alternatives considered**: Lower concurrency targets, higher latency budgets
