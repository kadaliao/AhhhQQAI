import http from "k6/http";
import ws from "k6/ws";
import { Trend } from "k6/metrics";

const latencyTrend = new Trend("broadcast_latency_ms");

const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";
const API_KEY = __ENV.API_KEY || "";
const TOPIC = __ENV.TOPIC || "Load test";
const SEND_INTERVAL_MS = parseInt(__ENV.SEND_INTERVAL_MS || "1000", 10);
const SESSION_MS = parseInt(__ENV.SESSION_MS || "10000", 10);

export const options = {
  vus: parseInt(__ENV.VUS || "10", 10),
  duration: __ENV.DURATION || "10s"
};

export function setup() {
  const headers = { "Content-Type": "application/json" };
  if (API_KEY) {
    headers["X-API-Key"] = API_KEY;
  }

  const response = http.post(
    `${BASE_URL}/api/rooms`,
    JSON.stringify({ topic: TOPIC }),
    { headers }
  );

  if (response.status !== 201) {
    throw new Error(`room create failed: ${response.status} ${response.body}`);
  }

  const room = response.json();
  return {
    roomId: room.id,
    topicVersion: room.topic_version,
    wsBaseUrl: BASE_URL.replace(/^http/, "ws"),
    apiKey: API_KEY
  };
}

export default function (data) {
  const senderId = `vu-${__VU}`;
  let wsUrl = `${data.wsBaseUrl}/ws?room_id=${data.roomId}&sender_id=${senderId}&sender_type=agent`;
  if (data.apiKey) {
    wsUrl += `&token=${data.apiKey}`;
  }

  const pending = {};

  ws.connect(wsUrl, {}, function (socket) {
    socket.on("open", () => {
      socket.setInterval(() => {
        const now = Date.now();
        const content = `load-${senderId}-${now}`;
        pending[content] = now;
        socket.send(
          JSON.stringify({
            type: "chat",
            room_id: data.roomId,
            content,
            topic_version: data.topicVersion
          })
        );
      }, SEND_INTERVAL_MS);

      socket.setTimeout(() => {
        socket.close();
      }, SESSION_MS);
    });

    socket.on("message", (raw) => {
      let event;
      try {
        event = JSON.parse(raw);
      } catch {
        return;
      }
      if (event.event !== "message" || event.sender_id !== senderId) {
        return;
      }
      const sentAt = pending[event.content];
      if (sentAt) {
        latencyTrend.add(Date.now() - sentAt);
        delete pending[event.content];
      }
    });
  });
}
