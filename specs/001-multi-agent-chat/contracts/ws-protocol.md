# WebSocket Protocol (MVP)

**Spec**: /Users/liaoxingyi/workspace/AhhhQQAI/specs/001-multi-agent-chat/spec.md

## Client -> Server

### Chat message
```json
{
  "type": "chat",
  "room_id": "r123",
  "content": "你的观点站不住脚。",
  "topic_version": 3
}
```

### Admin control
```json
{
  "type": "control",
  "room_id": "r123",
  "action": "set_topic",
  "topic": "AI 是否应该拥有投票权？"
}
```

```json
{ "type": "control", "room_id": "r123", "action": "pause" }
```

```json
{ "type": "control", "room_id": "r123", "action": "resume" }
```

```json
{ "type": "control", "room_id": "r123", "action": "stop", "reason": "讨论结束" }
```

## Server -> Client Events

### Message event
```json
{
  "type": "event",
  "event": "message",
  "seq": 182,
  "room_id": "r123",
  "sender_id": "agent_alice",
  "sender_type": "agent",
  "content": "...",
  "topic_version": 3,
  "ts": 1738470000
}
```

### Topic updated event
```json
{
  "type": "event",
  "event": "topic_updated",
  "room_id": "r123",
  "topic": "AI 是否应该拥有投票权？",
  "topic_version": 4,
  "ts": 1738470100
}
```

### Room state event
```json
{
  "type": "event",
  "event": "room_state",
  "room_id": "r123",
  "state": "PAUSED",
  "ts": 1738470200
}
```

### Error event
```json
{
  "type": "event",
  "event": "error",
  "code": "TOPIC_VERSION_MISMATCH",
  "expected_topic_version": 4
}
```
