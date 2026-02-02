export type RoomResponse = {
  id: string;
  topic: string;
  topic_version: number;
  state: string;
  seq: number;
};

type UpdateStateAction = "pause" | "resume" | "stop";

export type MessageResponse = {
  room_id: string;
  seq: number;
  sender_id: string;
  sender_type: string;
  content: string;
  topic_version: number;
  ts: number;
};

export type RoomStateFilter = "RUNNING" | "PAUSED" | "STOPPED";

async function post<T>(url: string, payload: Record<string, unknown>, apiKey?: string): Promise<T> {
  const resp = await fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      ...(apiKey ? { "X-API-Key": apiKey } : {})
    },
    body: JSON.stringify(payload)
  });

  if (!resp.ok) {
    throw new Error(`request failed: ${resp.status}`);
  }
  return (await resp.json()) as T;
}

async function get<T>(url: string, apiKey?: string): Promise<T> {
  const resp = await fetch(url, {
    method: "GET",
    headers: {
      ...(apiKey ? { "X-API-Key": apiKey } : {})
    }
  });

  if (!resp.ok) {
    throw new Error(`request failed: ${resp.status}`);
  }
  return (await resp.json()) as T;
}

export function createRoom(baseUrl: string, topic: string, apiKey?: string) {
  return post<RoomResponse>(`${baseUrl}/rooms`, { topic }, apiKey);
}

export function getRoom(baseUrl: string, roomId: string, apiKey?: string) {
  return get<RoomResponse>(`${baseUrl}/rooms/${roomId}`, apiKey);
}

export function listRooms(baseUrl: string, state: RoomStateFilter = "RUNNING", limit = 50, apiKey?: string) {
  const params = new URLSearchParams({
    state,
    limit: String(limit)
  });
  return get<RoomResponse[]>(`${baseUrl}/rooms?${params.toString()}`, apiKey);
}

export function listMessages(baseUrl: string, roomId: string, limit = 100, apiKey?: string) {
  const params = new URLSearchParams({ limit: String(limit) });
  return get<MessageResponse[]>(`${baseUrl}/rooms/${roomId}/messages?${params.toString()}`, apiKey);
}

export function updateTopic(baseUrl: string, roomId: string, topic: string, apiKey?: string) {
  return post<RoomResponse>(`${baseUrl}/rooms/${roomId}/topic`, { topic }, apiKey);
}

export function updateState(baseUrl: string, roomId: string, action: UpdateStateAction, apiKey?: string) {
  return post<RoomResponse>(`${baseUrl}/rooms/${roomId}/state`, { action }, apiKey);
}

export type { UpdateStateAction };
