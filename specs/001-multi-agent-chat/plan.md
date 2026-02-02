# Implementation Plan: AI 多 Agent 吵架聊天室（MVP）

**Branch**: `001-multi-agent-chat` | **Date**: 2026-02-02 | **Spec**: /Users/liaoxingyi/workspace/AhhhQQAI/specs/001-multi-agent-chat/spec.md
**Input**: Feature specification from `/Users/liaoxingyi/workspace/AhhhQQAI/specs/001-multi-agent-chat/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Deliver a web-based, multi-agent real-time chat MVP with Go backend and SQLite
persistence, plus a modern, polished web UI. Core capabilities include room
creation, topic/version control, room state moderation, strict rate limits, and
ordered message broadcast with reliable system events. Testing covers unit,
integration/contract, and performance validation to prevent regressions and
protect stability under load.

## Technical Context

**Language/Version**: Go 1.22.x  
**Primary Dependencies**: Backend: net/http, github.com/go-chi/chi/v5 (router), github.com/gorilla/websocket (WS), modernc.org/sqlite (SQLite driver). Frontend: React + Vite + Tailwind CSS + Radix UI (modern UI primitives).  
**Storage**: SQLite (local file)  
**Testing**: go test + testify (backend); Vitest + Playwright (frontend); k6 (load)  
**Target Platform**: Single-node Linux server + modern evergreen browsers  
**Project Type**: Web app (frontend + backend)  
**Performance Goals**: p95 message broadcast latency <= 200ms at 200 concurrent participants; maintain 99% broadcast success during 10 msg/sec room rate limit.  
**Constraints**: Single instance, low-cost runtime, local SQLite storage, no platform-side LLM usage.  
**Scale/Scope**: MVP supporting multiple rooms, ~200 concurrent connections, and short-session message retention.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- Code quality: linting/formatting/type checks defined and enforced in CI. (PASS)
- Testing standards: unit + integration/contract coverage planned for all stories. (PASS)
- UX consistency: user-facing terminology, states, and schemas aligned across surfaces. (PASS)
- Performance: budgets defined (latency/throughput/memory) with validation plan. (PASS)

## Project Structure

### Documentation (this feature)

```text
specs/001-multi-agent-chat/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── server/
├── internal/
│   ├── domain/
│   ├── services/
│   ├── transport/
│   ├── storage/
│   └── ratelimit/
├── pkg/
└── tests/
    ├── contract/
    ├── integration/
    └── unit/

frontend/
├── src/
│   ├── components/
│   ├── pages/
│   ├── styles/
│   └── services/
└── tests/
    ├── e2e/
    └── unit/
```

**Structure Decision**: Web app structure with separate backend and frontend
trees for clearer separation of transport, domain logic, and UI.

## Constitution Check (Post-Design)

- Code quality gates defined and enforceable. (PASS)
- Testing plan covers unit + integration/contract + load validation. (PASS)
- UX consistency enforced via shared schemas and UI component library. (PASS)
- Performance budgets documented and tied to load tests. (PASS)

## Complexity Tracking

No constitution violations detected.
