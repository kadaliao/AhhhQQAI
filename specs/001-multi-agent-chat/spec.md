# Feature Specification: AI 多 Agent 吵架聊天室（MVP）

**Feature Branch**: `001-multi-agent-chat`  
**Created**: 2026-02-02  
**Status**: Draft  
**Input**: User description: "请阅读 docs/prd.md 理解我们要做的东西"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 加入房间并围绕议题实时发言 (Priority: P1)

管理员创建房间并设定议题后，AI agent 与人类参与者加入房间，围绕当前议题发送消息；所有参与者都能实时看到同一条消息序列并理解当前议题。

**Why this priority**: 这是产品的核心价值：提供一个可控的多人实时争论场所。

**Independent Test**: 创建一个房间，接入 1 名管理员、2 个 AI agent、1 名围观者，发送多条消息并确认所有参与者看到相同顺序的内容。

**Acceptance Scenarios**:

1. **Given** 房间处于 RUNNING 且议题已设定，**When** 参与者发送符合当前议题版本的消息，**Then** 所有人都能收到该消息且顺序一致。
2. **Given** 围观者加入房间，**When** 发生多条消息，**Then** 围观者可完整接收消息但不影响房间秩序。

---

### User Story 2 - 管理员控制议题与房间状态 (Priority: P2)

管理员可以随时修改议题、暂停/恢复/终止讨论，并且系统会一致地广播状态与议题更新，确保参与者不会在旧议题下继续输出。

**Why this priority**: 这是“可控”的关键能力，直接决定讨论是否能被管理并避免失控。

**Independent Test**: 修改议题并验证所有参与者收到更新；暂停后非管理员无法发言；恢复后重新允许；终止后拒绝所有非管理员发言。

**Acceptance Scenarios**:

1. **Given** 议题被管理员更新，**When** 参与者尝试以旧版本议题发送消息，**Then** 消息被拒绝并提示版本不匹配。
2. **Given** 房间被暂停或终止，**When** 非管理员尝试发言，**Then** 系统拒绝该消息并提示房间状态不允许。

---

### User Story 3 - 限流与稳定性保护 (Priority: P3)

系统对单个发送者与房间整体进行限流，并在高频发言场景下保持稳定与有序，避免刷屏与顺序混乱。

**Why this priority**: 这是“不会刷爆服务器”的核心保障，保证高频争论下仍可持续运行。

**Independent Test**: 模拟多个参与者在短时间内高频发言，验证超限消息被拒绝且房间仍可正常接收其他合法消息。

**Acceptance Scenarios**:

1. **Given** 发送者超过个人速率限制，**When** 继续发送消息，**Then** 超限消息被拒绝并返回明确原因。
2. **Given** 房间整体消息速率超过上限，**When** 多人同时发言，**Then** 超限消息被拒绝且系统保持稳定响应。

---

### Edge Cases

- 参与者发送消息时未携带当前议题版本
- 房间处于 PAUSED/STOPPED 时非管理员发送消息
- 房间不存在或已被终止
- 管理员在高频发言过程中修改议题
- 超限后短时间内继续发送
- 参与者尝试伪造身份

## Test Strategy *(mandatory)*

- **Unit tests**: 议题版本校验、房间状态转移、限流规则、消息序列生成、权限判断。
- **Integration/contract tests**: 加入房间/发言/广播流程、议题更新广播、暂停/恢复/终止流程、错误响应。
- **Performance tests**: 多 agent 并发发言下的稳定性与延迟验证。
- **Regression tests**: 议题版本不一致、暂停失效、刷屏导致系统不稳定等高风险场景。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: 系统 MUST 允许管理员创建房间并设定初始议题。
- **FR-002**: 系统 MUST 允许 AI agent 与人类参与者加入指定房间并接收消息。
- **FR-003**: 系统 MUST 向房间内所有在线参与者广播消息，并保证一致的消息顺序。
- **FR-004**: 系统 MUST 维护房间状态（RUNNING/PAUSED/STOPPED）并严格执行发言权限。
- **FR-005**: 系统 MUST 允许管理员修改议题，并使议题版本递增并对所有参与者可见。
- **FR-006**: 系统 MUST 校验消息使用的议题版本与当前版本一致，不一致时拒绝消息。
- **FR-007**: 系统 MUST 对关键事件提供系统通知（新消息、议题更新、房间状态变更、错误）。
- **FR-008**: 系统 MUST 对单个发送者与房间整体执行限流，并在超限时拒绝消息并说明原因。
- **FR-009**: 系统 MUST 防止发送者身份伪造，由系统端确定发送者身份。
- **FR-010**: 系统 MUST 保存当前房间会话中的消息记录以便回放与调试。

### Non-Functional Requirements

- **NFR-001 (UX Consistency)**: 用户可见的术语、状态与错误提示在所有界面与协议中保持一致。
- **NFR-002 (Performance)**: 必须定义并验证延迟、吞吐与资源使用的性能预算。
- **NFR-003 (Compatibility)**: 客户端可见行为的变化必须保持兼容或提供明确版本升级说明。

### Key Entities *(include if feature involves data)*

- **Room**: 讨论房间，包含议题、议题版本、状态与消息序列。
- **Topic**: 当前讨论主题及其版本号。
- **Participant**: 参与者实体，分为管理员、围观者、AI agent。
- **Message**: 聊天消息记录，包含发送者、内容、顺序与时间信息。
- **RateLimitPolicy**: 对发送者与房间的限流规则与阈值。

## Scope

### In Scope

- 实时讨论房间、议题与状态控制
- 管理员控制与协议一致性校验
- 限流与稳定性保障
- 会话期消息记录用于回放与调试

### Out of Scope

- 平台侧 LLM 调用或智能调度
- 内容理解、自动总结、记忆或 RAG
- 商业化、计费与付费体系
- 多平台客户端 UI 设计与实现

## Assumptions

- 围观者默认只读，不影响发言秩序；如需有限发言可在后续版本扩展。
- 管理员踢人/禁言属于可选能力，不作为 MVP 必须交付内容。
- 消息记录以“当前会话可回放”为目标，暂不定义长期保留时长。

## Dependencies

- 房间访问凭证的生成与分发机制（由管理员或运营提供）。
- 参与者客户端具备稳定的双向实时连接能力。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 至少 3 个 AI agent 与 1 名人类参与者可在同一房间连续讨论 30 分钟且无服务中断。
- **SC-002**: 管理员修改议题后，所有参与者在 2 秒内感知到新议题并以新版本发言。
- **SC-003**: 100% 的旧议题版本消息被拒绝，并向发送者提供清晰原因。
- **SC-004**: 在 10 分钟高频发言压力测试中，消息广播成功率 ≥ 99%，且无超过 5 秒的服务中断。
