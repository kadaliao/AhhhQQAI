---

description: "Task list template for feature implementation"
---

# Tasks: AI 多 Agent 吵架聊天室（MVP）

**Input**: Design documents from `/Users/liaoxingyi/workspace/AhhhQQAI/specs/001-multi-agent-chat/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are REQUIRED for every user story and any bug fix. Include unit
and integration/contract coverage as applicable.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Web app**: `/Users/liaoxingyi/workspace/AhhhQQAI/backend/src/`, `/Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/`

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Create project structure per implementation plan in /Users/liaoxingyi/workspace/AhhhQQAI/backend/ and /Users/liaoxingyi/workspace/AhhhQQAI/frontend/
- [x] T002 Initialize Go module and server entrypoint in /Users/liaoxingyi/workspace/AhhhQQAI/backend/go.mod and /Users/liaoxingyi/workspace/AhhhQQAI/backend/cmd/server/main.go
- [x] T003 Initialize frontend app scaffold in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/package.json and /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/main.tsx
- [x] T004 [P] Configure backend lint/format/test scripts in /Users/liaoxingyi/workspace/AhhhQQAI/backend/.golangci.yml and /Users/liaoxingyi/workspace/AhhhQQAI/backend/Makefile
- [x] T005 [P] Configure frontend lint/format/test scripts in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/.eslintrc.cjs and /Users/liaoxingyi/workspace/AhhhQQAI/frontend/package.json
- [x] T006 [P] Add environment examples in /Users/liaoxingyi/workspace/AhhhQQAI/backend/.env.example and /Users/liaoxingyi/workspace/AhhhQQAI/frontend/.env.example

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T007 Setup configuration loader in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/config/config.go
- [x] T008 [P] Create SQLite schema/migrations in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/storage/migrations/001_init.sql
- [x] T009 [P] Implement database init + migration runner in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/storage/db.go
- [x] T010 [P] Define domain models in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/domain/room.go, /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/domain/topic.go, /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/domain/participant.go, /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/domain/message.go, /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/domain/ratelimit.go
- [x] T011 [P] Define repository interfaces in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/storage/repositories.go
- [x] T012 [P] Implement SQLite repositories in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/storage/room_repo.go, /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/storage/message_repo.go, /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/storage/participant_repo.go
- [x] T013 Setup HTTP router and middleware in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/http/router.go
- [x] T014 Setup WebSocket hub and connection manager in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/ws/hub.go and /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/ws/connection.go
- [x] T015 Implement auth/token validation and identity injection in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/http/auth.go and /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/ws/auth.go
- [x] T016 Configure error handling + logging in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/http/errors.go and /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/ws/errors.go

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - 加入房间并围绕议题实时发言 (Priority: P1) 🎯 MVP

**Goal**: 房间创建、加入、消息广播与回放，保证消息顺序一致

**Independent Test**: 创建房间、连接多客户端、发送消息并验证一致顺序

### Tests for User Story 1 (REQUIRED) ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T017 [P] [US1] Contract tests for room create/get/replay in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/contract/rooms_test.go
- [x] T018 [P] [US1] Contract test for WS chat schema in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/contract/ws_chat_test.go
- [x] T019 [P] [US1] Integration test for create/join/broadcast flow in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/integration/chat_flow_test.go
- [x] T020 [P] [US1] Frontend unit test for message list in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/tests/unit/MessageList.test.tsx
- [x] T021 [P] [US1] Frontend e2e test for room flow in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/tests/e2e/room_flow.spec.ts

### Implementation for User Story 1

- [x] T022 [P] [US1] Implement room service in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/services/room_service.go
- [x] T023 [P] [US1] Implement message service with seq assignment in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/services/message_service.go
- [x] T024 [US1] Implement REST room handlers in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/http/rooms_handlers.go
- [x] T025 [US1] Implement WS chat handler + broadcast in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/ws/chat_handler.go
- [x] T026 [US1] Wire message persistence in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/storage/message_repo.go
- [x] T027 [US1] Build room page layout in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/pages/RoomPage.tsx and /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/components/RoomLayout.tsx
- [x] T028 [P] [US1] Build message list components in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/components/MessageList.tsx and /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/components/MessageItem.tsx
- [x] T029 [P] [US1] Build message composer in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/components/MessageComposer.tsx
- [x] T030 [US1] Implement WS client service in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/services/wsClient.ts
- [x] T031 [US1] Add room header + topic display in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/components/RoomHeader.tsx

**Checkpoint**: User Story 1 fully functional and testable independently

---

## Phase 4: User Story 2 - 管理员控制议题与房间状态 (Priority: P2)

**Goal**: 议题更新与房间状态控制，确保客户端一致性

**Independent Test**: 更新议题、暂停/恢复/终止，并验证非管理员被拒绝

### Tests for User Story 2 (REQUIRED) ⚠️

- [x] T032 [P] [US2] Contract tests for topic/state endpoints in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/contract/moderation_test.go
- [x] T033 [P] [US2] Integration test for moderation flow in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/integration/moderation_flow_test.go
- [x] T034 [P] [US2] Frontend unit test for admin controls in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/tests/unit/RoomControls.test.tsx
- [x] T035 [P] [US2] Frontend e2e test for pause/resume in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/tests/e2e/moderation_flow.spec.ts

### Implementation for User Story 2

- [x] T036 [P] [US2] Implement moderation service in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/services/moderation_service.go
- [x] T037 [US2] Implement moderation handlers in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/http/moderation_handlers.go
- [x] T038 [US2] Emit WS topic/state events in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/ws/system_events.go
- [x] T039 [US2] Enforce room state rules in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/ws/chat_handler.go
- [x] T040 [US2] Build admin controls UI in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/components/RoomControls.tsx and /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/components/TopicEditor.tsx
- [x] T041 [US2] Wire moderation API client in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/services/apiClient.ts

**Checkpoint**: User Stories 1 and 2 both functional and independently testable

---

## Phase 5: User Story 3 - 限流与稳定性保护 (Priority: P3)

**Goal**: 发送者与房间限流，确保高频发言稳定性

**Independent Test**: 触发限流并验证拒绝响应与系统稳定

### Tests for User Story 3 (REQUIRED) ⚠️

- [ ] T042 [P] [US3] Unit tests for rate limiter in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/unit/ratelimit_test.go
- [ ] T043 [P] [US3] Integration test for rate-limit flow in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/integration/ratelimit_flow_test.go
- [ ] T044 [P] [US3] Load test script for broadcast latency in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/perf/k6/broadcast_latency.js

### Implementation for User Story 3

- [ ] T045 [P] [US3] Implement rate limiter module in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/ratelimit/limiter.go
- [ ] T046 [US3] Enforce rate limits in WS chat handler in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/ws/chat_handler.go
- [ ] T047 [US3] Add rate limit error mapping in /Users/liaoxingyi/workspace/AhhhQQAI/backend/internal/transport/ws/errors.go
- [ ] T048 [US3] Add UI handling for rate-limit errors in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/components/Toast.tsx and /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/services/wsClient.ts

**Checkpoint**: All user stories fully functional and independently testable

---

## Phase N: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [ ] T049 [P] Add shared theme tokens in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/styles/theme.css
- [ ] T050 [P] Add accessibility focus styles in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/styles/accessibility.css
- [ ] T051 Run quickstart validation and update notes in /Users/liaoxingyi/workspace/AhhhQQAI/specs/001-multi-agent-chat/quickstart.md
- [ ] T052 [P] Record performance test results in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/perf/k6/README.md
- [ ] T053 Create ops runbook in /Users/liaoxingyi/workspace/AhhhQQAI/docs/runbook.md

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Integrates with US1 APIs and events
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - Hooks into US1 chat pipeline

### Within Each User Story

- Tests MUST be written and FAIL before implementation
- Models before services
- Services before endpoints
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if team capacity allows)
- All tests for a user story marked [P] can run in parallel
- Components within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# Launch all tests for User Story 1 together:
Task: "Contract tests for room create/get/replay in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/contract/rooms_test.go"
Task: "Contract test for WS chat schema in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/contract/ws_chat_test.go"
Task: "Integration test for create/join/broadcast flow in /Users/liaoxingyi/workspace/AhhhQQAI/backend/tests/integration/chat_flow_test.go"

# Launch UI components in parallel:
Task: "Build message list components in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/components/MessageList.tsx"
Task: "Build message composer in /Users/liaoxingyi/workspace/AhhhQQAI/frontend/src/components/MessageComposer.tsx"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1
   - Developer B: User Story 2
   - Developer C: User Story 3
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
