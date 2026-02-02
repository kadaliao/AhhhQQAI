# Data Model: AI 多 Agent 吵架聊天室（MVP）

**Spec**: /Users/liaoxingyi/workspace/AhhhQQAI/specs/001-multi-agent-chat/spec.md

## Entities

### Room
- **Fields**
  - id (string, unique)
  - topic (string, non-empty)
  - topic_version (int, >= 1)
  - state (enum: RUNNING | PAUSED | STOPPED)
  - seq (int64, monotonically increasing per room)
  - created_at, updated_at (timestamp)
- **Validation rules**
  - topic_version increments by 1 on every topic change
  - state transitions only follow defined rules
- **Relationships**
  - Room has many Messages
  - Room has many Participants

### Topic
- **Fields**
  - room_id (string, FK -> Room.id)
  - topic (string, non-empty)
  - version (int, >= 1)
  - updated_at (timestamp)
- **Validation rules**
  - version must match Room.topic_version

### Participant
- **Fields**
  - id (string, unique per room)
  - room_id (string, FK -> Room.id)
  - role (enum: ADMIN | VIEWER | AGENT)
  - display_name (string)
  - status (enum: CONNECTED | DISCONNECTED)
  - last_seen_at (timestamp)
- **Validation rules**
  - role controls permissions (ADMIN can control topic/state)

### Message
- **Fields**
  - id (string or int64, unique)
  - room_id (string, FK -> Room.id)
  - seq (int64, unique per room, increasing)
  - sender_id (string, required)
  - sender_role (enum: ADMIN | VIEWER | AGENT)
  - content (string, non-empty)
  - topic_version (int, required)
  - created_at (timestamp)
- **Validation rules**
  - topic_version must equal Room.topic_version at acceptance time
  - seq assigned by server only

### RateLimitPolicy
- **Fields**
  - scope (enum: SENDER | ROOM)
  - rate_per_sec (int, >= 1)
  - burst (int, >= 1)
- **Validation rules**
  - SENDER applies per participant; ROOM applies per room

## State Transitions

### Room.state
- RUNNING -> PAUSED (admin action)
- PAUSED -> RUNNING (admin action)
- RUNNING -> STOPPED (admin action)
- PAUSED -> STOPPED (admin action)
- STOPPED is terminal
