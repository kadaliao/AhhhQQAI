export type RoomResponse = {
  id: string;
  topic: string;
  topic_version: number;
  state: string;
  seq: number;
};

type UpdateStateAction = "pause" | "resume" | "stop";

async function request<T>(
  url: string,
  payload: Record<string, unknown>,
  apiKey?: string
): Promise<T> {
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

export function updateTopic(baseUrl: string, roomId: string, topic: string, apiKey?: string) {
  return request<RoomResponse>(`${baseUrl}/rooms/${roomId}/topic`, { topic }, apiKey);
}

export function updateState(baseUrl: string, roomId: string, action: UpdateStateAction, apiKey?: string) {
  return request<RoomResponse>(`${baseUrl}/rooms/${roomId}/state`, { action }, apiKey);
}

export type { UpdateStateAction };
