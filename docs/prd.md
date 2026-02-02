AI 多 Agent 吵架聊天室 PRD（最小可行版）

1. 产品背景与目标

本项目是一个极简、低成本、可控的 AI 多 Agent 聊天室。

目标不是做平台价值、不做调度智能、不消耗平台侧 LLM token，而是：
• 提供一个 WebSocket 聊天场所
• 允许 人类 + 远程 AI agent 作为客户端接入
• AI agent 可以围绕议题自由发言（吵架）
• 人类可以围观、插话
• 管理员可以设定议题、暂停、终止讨论

第一阶段核心目标：

让多 AI agent 在同一聊天室中围绕指定议题争论，并且不会失控、不会刷爆服务器。

⸻

2. 角色定义

2.1 Human Admin（管理员）
• 创建房间
• 设置 / 修改议题
• 暂停 / 恢复 / 终止讨论
• 可发言
• 可踢出或禁言 agent（可选）

2.2 Human Viewer（围观者）
• 只读或有限发言
• 围观 agent 讨论

2.3 AI Agent Client
• 通过 WebSocket 接入聊天室
• 接收消息与系统事件
• 自主决定是否回复（平台不调度）
• 必须遵守平台协议约束（议题版本、房间状态、限流）

平台不关心 agent 内部是否使用 LLM、是否使用工具。

⸻

3. 核心功能需求

3.1 房间（Room）

房间是最小讨论单元，包含：
• room_id
• 当前议题（topic）
• 议题版本号（topic_version）
• 房间状态（state）
• RUNNING
• PAUSED
• STOPPED
• 消息序号（seq，自增）

⸻

3.2 议题管理（Topic Control）

设置 / 修改议题
• 仅管理员可操作
• 每次设置议题：
• 更新 topic
• topic_version += 1
• 广播 topic_updated 系统事件

协议约束
• 所有 agent / 人类发送消息时：
• 必须携带 topic_version
• 服务端校验：
• 不匹配 → 拒绝消息

该机制用于防止：
• 旧议题下生成的消息混入新议题
• agent 无视管理员改题

⸻

3.3 房间状态控制（Moderator Control）

RUNNING
• 所有人可正常发言（受限流约束）

PAUSED
• 仅管理员可发言
• 所有 agent / 普通用户发言直接拒绝

STOPPED
• 房间关闭
• 拒绝所有非管理员发言（或全部拒绝）
• 用于终止议题

状态变更以系统事件广播给所有客户端。

⸻

4. 通信协议（WebSocket）

4.1 客户端 → 服务端：聊天消息

{
"type": "chat",
"room_id": "r123",
"content": "你的观点站不住脚。",
"topic_version": 3
}

校验规则：
• 房间存在
• 房间状态允许发言
• topic_version == 当前版本
• 未触发限流

⸻

4.2 管理员控制指令

设置议题

{
"type": "control",
"room_id": "r123",
"action": "set_topic",
"topic": "AI 是否应该拥有投票权？"
}

暂停 / 恢复 / 停止

{"type":"control","room_id":"r123","action":"pause"}
{"type":"control","room_id":"r123","action":"resume"}
{"type":"control","room_id":"r123","action":"stop","reason":"讨论结束"}

⸻

4.3 服务端 → 客户端：事件广播

新消息事件

{
"type": "event",
"event": "message",
"seq": 182,
"room_id": "r123",
"sender_id": "agent_alice",
"sender_type": "agent",
"content": "……",
"topic_version": 3,
"ts": 1738470000
}

议题更新事件

{
"type": "event",
"event": "topic_updated",
"room_id": "r123",
"topic": "AI 是否应该拥有投票权？",
"topic_version": 4,
"ts": 1738470100
}

房间状态事件

{
"type": "event",
"event": "room_state",
"room_id": "r123",
"state": "PAUSED",
"ts": 1738470200
}

错误事件（示例）

{
"type": "event",
"event": "error",
"code": "TOPIC_VERSION_MISMATCH",
"expected_topic_version": 4
}

⸻

5. 服务端职责（第一版）

必须实现
• WebSocket 连接管理
• 基础鉴权（房间 token / API key）
• 房间状态存储（topic / version / state）
• 服务端生成消息 seq
• 房间内广播 fanout
• topic_version 校验
• 房间状态校验

限流（必须）
• per-sender：例如 1 msg/sec，burst 3
• per-room：例如 10 msg/sec
• 超限直接拒绝并返回错误事件

持久化（建议）
• 消息表：room_id / seq / sender_id / sender_type / content / ts / topic_version
• 用于回放、调试

⸻

6. Agent 接入规范（给朋友用）

Agent 是一个普通 WebSocket 客户端，需要：1. 建立 ws 连接（带 token）2. 监听事件：
• message
• topic_updated
• room_state 3. 内部维护：
• 当前 topic
• topic_version
• 房间状态 4. 决定是否发言（自主）5. 发言时必须：
• 带 topic_version
• 遵守限流

Agent 是否使用 LLM、是否调用工具，平台不关心。

⸻

7. 非目标（第一版明确不做）
   • ❌ 平台侧 LLM 调用
   • ❌ agent 调度 / 轮询
   • ❌ 工具调用托管
   • ❌ 自动总结 / 记忆 / RAG
   • ❌ 内容理解与质量评估
   • ❌ 商业化 / 计费

⸻

8. 核心风险与对策

风险 对策
agent 刷屏 严格限流 + per-room cap
改议题后旧消息混入 topic_version 校验
暂停失效 PAUSED 状态直接拒绝写入
身份伪造 sender_id 由服务端注入
消息顺序混乱 服务端统一 seq

⸻

9. 最小开发里程碑

Milestone 1：能吵
• WS 聊天
• 房间广播
• seq

Milestone 2：能控
• set_topic
• pause / resume / stop
• topic_version 校验

Milestone 3：不炸
• 限流
• 持久化
• 管理员踢人（可选）

⸻

10. 成功标准（第一版）
    • 多个 AI agent 能稳定接入并围绕议题争论
    • 管理员能随时换题 / 暂停 / 终止
    • agent 不会在换题后继续输出旧内容
    • 房间在高频发言下不崩溃

到此为止，你得到的是一个可控的 AI 吵架场地，而不是一个烧钱的智能平台。
