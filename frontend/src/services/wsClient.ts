export type WSMessageEvent = {
  type: "event";
  event: "message" | "topic_updated" | "room_state" | "error";
  room_id?: string;
  seq?: number;
  sender_id?: string;
  sender_type?: string;
  content?: string;
  topic?: string;
  topic_version?: number;
  state?: string;
  ts?: number;
  code?: string;
  expected_topic_version?: number;
};

export type WSErrorNotice = {
  code: string;
  message: string;
  level: "warning" | "error";
  expectedTopicVersion?: number;
};

const ERROR_MESSAGES: Record<string, { message: string; level: WSErrorNotice["level"] }> = {
  RATE_LIMIT_SENDER: {
    message: "You're sending messages too fast. Slow down a bit.",
    level: "warning"
  },
  RATE_LIMIT_ROOM: {
    message: "This room is moving fast. Try again in a moment.",
    level: "warning"
  }
};

export function mapWSError(event: WSMessageEvent): WSErrorNotice | null {
  if (event.event !== "error" || !event.code) {
    return null;
  }
  const mapped = ERROR_MESSAGES[event.code];
  if (!mapped) {
    return null;
  }
  return {
    code: event.code,
    message: mapped.message,
    level: mapped.level,
    expectedTopicVersion: event.expected_topic_version
  };
}

export type ChatSendPayload = {
  type: "chat";
  room_id: string;
  content: string;
  topic_version: number;
};

export type ControlSendPayload = {
  type: "control";
  room_id: string;
  action: "set_topic" | "pause" | "resume" | "stop";
  topic?: string;
  reason?: string;
};

type WSClientOptions = {
  baseUrl: string;
  roomId: string;
  token?: string;
  senderId?: string;
  senderType?: string;
  onEvent?: (event: WSMessageEvent) => void;
  onError?: (notice: WSErrorNotice) => void;
};

export class WSClient {
  private ws: WebSocket | null = null;
  private opts: WSClientOptions;

  constructor(opts: WSClientOptions) {
    this.opts = opts;
  }

  connect() {
    const params = new URLSearchParams({
      room_id: this.opts.roomId
    });
    if (this.opts.token) {
      params.set("token", this.opts.token);
    }
    if (this.opts.senderId) {
      params.set("sender_id", this.opts.senderId);
    }
    if (this.opts.senderType) {
      params.set("sender_type", this.opts.senderType);
    }

    this.ws = new WebSocket(`${this.opts.baseUrl}?${params.toString()}`);
    this.ws.onmessage = (event) => {
      try {
        const parsed = JSON.parse(event.data) as WSMessageEvent;
        const notice = mapWSError(parsed);
        if (notice) {
          this.opts.onError?.(notice);
        }
        this.opts.onEvent?.(parsed);
      } catch {
        // ignore malformed messages
      }
    };
  }

  disconnect() {
    this.ws?.close();
    this.ws = null;
  }

  sendChat(payload: ChatSendPayload) {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      return;
    }
    this.ws.send(JSON.stringify(payload));
  }

  sendControl(payload: ControlSendPayload) {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      return;
    }
    this.ws.send(JSON.stringify(payload));
  }
}
