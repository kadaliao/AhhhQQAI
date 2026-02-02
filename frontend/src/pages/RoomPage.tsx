import { useCallback, useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import RoomLayout from "../components/RoomLayout";
import RoomHeader from "../components/RoomHeader";
import MessageList, { ChatMessage } from "../components/MessageList";
import MessageComposer from "../components/MessageComposer";
import RoomControls, { type RoomAction, type RoomState } from "../components/RoomControls";
import TopicEditor from "../components/TopicEditor";
import { ToastStack, type ToastItem } from "../components/Toast";
import {
  createRoom,
  getRoom,
  listMessages,
  listRooms,
  updateState,
  updateTopic,
  type MessageResponse,
  type RoomResponse,
  type RoomStateFilter
} from "../services/apiClient";
import { WSClient, type WSMessageEvent } from "../services/wsClient";

function RoomPage() {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [topic, setTopic] = useState("");
  const [topicVersion, setTopicVersion] = useState(1);
  const [roomState, setRoomState] = useState<RoomState>("RUNNING");
  const [isTopicSaving, setIsTopicSaving] = useState(false);
  const [isStateSaving, setIsStateSaving] = useState(false);
  const [roomId, setRoomId] = useState<string | null>(null);
  const [roomSeq, setRoomSeq] = useState(0);
  const [pendingTopic, setPendingTopic] = useState("");
  const [pendingRoomId, setPendingRoomId] = useState("");
  const [senderId, setSenderId] = useState(() => `guest-${Math.floor(Math.random() * 10000)}`);
  const [senderType, setSenderType] = useState("admin");
  const [isBusy, setIsBusy] = useState(false);
  const [runningRooms, setRunningRooms] = useState<RoomResponse[]>([]);
  const [toasts, setToasts] = useState<ToastItem[]>([]);
  const wsRef = useRef<WSClient | null>(null);

  const apiBaseUrl = (import.meta.env.VITE_API_BASE as string | undefined) ?? "/api";
  const wsBaseUrl =
    (import.meta.env.VITE_WS_URL as string | undefined) ??
    `${window.location.protocol === "https:" ? "wss" : "ws"}://${window.location.host}/ws`;
  const apiKey = import.meta.env.VITE_API_KEY as string | undefined;
  const demoMode = new URLSearchParams(window.location.search).get("demo") === "1";
  const enableApi = !demoMode;
  const apiOrigin = apiBaseUrl.startsWith("http")
    ? apiBaseUrl.replace(/\/api\/?$/, "")
    : window.location.origin;
  const agentGuideUrl = `${apiOrigin}/agents/guide`;
  const agentSkillUrl = `${apiOrigin}/agents/skill`;

  const roomStats = useMemo(() => {
    if (!roomId) {
      return {
        participants: 0,
        state: roomState
      };
    }
    const unique = new Set(messages.map((message) => message.senderId));
    if (senderId) {
      unique.add(senderId);
    }
    return {
      participants: Math.max(1, unique.size),
      state: roomState
    };
  }, [messages, roomId, roomState, senderId]);

  useEffect(() => {
    return () => {
      wsRef.current?.disconnect();
      wsRef.current = null;
    };
  }, []);

  const pushToast = (message: string, tone: ToastItem["tone"] = "info") => {
    const id = `${Date.now()}-${Math.random()}`;
    setToasts((prev) => [...prev, { id, message, tone }]);
  };

  const dismissToast = (id: string) => {
    setToasts((prev) => prev.filter((toast) => toast.id !== id));
  };

  const copyText = async (value: string) => {
    try {
      await navigator.clipboard.writeText(value);
      pushToast("Copied to clipboard.");
    } catch {
      pushToast("Copy failed. Please copy manually.", "warning");
    }
  };

  const connectWS = (nextRoomId: string) => {
    if (!enableApi) {
      return;
    }
    wsRef.current?.disconnect();
    const client = new WSClient({
      baseUrl: wsBaseUrl,
      roomId: nextRoomId,
      token: apiKey,
      senderId,
      senderType,
      onEvent: handleEvent,
      onError: (notice) => {
        pushToast(notice.message, notice.level === "warning" ? "warning" : "error");
      }
    });
    wsRef.current = client;
    client.connect();
  };

  const handleEvent = (event: WSMessageEvent) => {
    if (event.event === "message" && event.seq && event.content && event.sender_id) {
      const next: ChatMessage = {
        id: `${event.room_id ?? "room"}-${event.seq}`,
        seq: event.seq,
        senderId: event.sender_id,
        senderType: event.sender_type ?? "viewer",
        content: event.content,
        topicVersion: event.topic_version ?? topicVersion,
        ts: event.ts ?? Math.floor(Date.now() / 1000)
      };
      setMessages((prev) => {
        if (prev.some((msg) => msg.seq === next.seq)) {
          return prev;
        }
        return [...prev, next].sort((a, b) => a.seq - b.seq);
      });
      setRoomSeq(event.seq);
    }
    if (event.event === "topic_updated" && event.topic) {
      setTopic(event.topic);
      if (event.topic_version) {
        setTopicVersion(event.topic_version);
      }
    }
    if (event.event === "room_state" && event.state) {
      setRoomState(event.state as RoomState);
    }
  };

  const hydrateMessages = (items: MessageResponse[]) => {
    const mapped = items
      .map((msg) => ({
        id: `${msg.room_id}-${msg.seq}`,
        seq: msg.seq,
        senderId: msg.sender_id,
        senderType: msg.sender_type,
        content: msg.content,
        topicVersion: msg.topic_version,
        ts: msg.ts
      }))
      .sort((a, b) => a.seq - b.seq);
    setMessages(mapped);
    if (mapped.length) {
      setRoomSeq(mapped[mapped.length - 1].seq);
    }
  };

  const enterRoom = (room: RoomResponse) => {
    setRoomId(room.id);
    setTopic(room.topic);
    setTopicVersion(room.topic_version);
    setRoomState(room.state as RoomState);
    setRoomSeq(room.seq);
    setMessages([]);
    connectWS(room.id);
  };

  const loadRooms = useCallback(
    async (state: RoomStateFilter = "RUNNING") => {
      if (!enableApi) {
        setRunningRooms([]);
        return;
      }
      try {
        const rooms = await listRooms(apiBaseUrl, state, 50, apiKey);
        setRunningRooms(rooms);
      } catch {
        pushToast("Failed to load running rooms.", "warning");
      }
    },
    [apiBaseUrl, apiKey, enableApi]
  );

  useEffect(() => {
    if (!roomId) {
      void loadRooms();
    }
  }, [loadRooms, roomId]);

  const joinRoomById = async (nextRoomId: string) => {
    if (!nextRoomId.trim()) {
      pushToast("Please provide a room ID.", "warning");
      return;
    }
    setIsBusy(true);
    try {
      if (!enableApi) {
        const demoRoom: RoomResponse = {
          id: nextRoomId.trim(),
          topic: "Demo topic",
          topic_version: 1,
          state: "RUNNING",
          seq: 0
        };
        enterRoom(demoRoom);
        return;
      }
      const room = await getRoom(apiBaseUrl, nextRoomId.trim(), apiKey);
      enterRoom(room);
      const history = await listMessages(apiBaseUrl, room.id, 100, apiKey);
      hydrateMessages(history);
    } catch (err) {
      pushToast("Failed to join room. Check the room ID.", "error");
    } finally {
      setIsBusy(false);
    }
  };

  const handleCreateRoom = async (event: FormEvent) => {
    event.preventDefault();
    if (!pendingTopic.trim()) {
      pushToast("Please provide a topic.", "warning");
      return;
    }
    setIsBusy(true);
    try {
      if (!enableApi) {
        const demoRoom: RoomResponse = {
          id: `demo-${Math.floor(Math.random() * 10000)}`,
          topic: pendingTopic.trim(),
          topic_version: 1,
          state: "RUNNING",
          seq: 0
        };
        enterRoom(demoRoom);
        setPendingTopic("");
        return;
      }
      const room = await createRoom(apiBaseUrl, pendingTopic.trim(), apiKey);
      enterRoom(room);
      setPendingTopic("");
    } catch (err) {
      pushToast("Failed to create room. Is the backend running?", "error");
    } finally {
      setIsBusy(false);
    }
  };

  const handleJoinRoom = async (event: FormEvent) => {
    event.preventDefault();
    const targetId = pendingRoomId.trim();
    setPendingRoomId("");
    await joinRoomById(targetId);
  };

  const handleSend = (content: string) => {
    if (!content.trim() || roomState !== "RUNNING") {
      return;
    }
    if (!roomId) {
      return;
    }
    if (!enableApi) {
      const nextSeq = roomSeq + 1;
      const next: ChatMessage = {
        id: `${roomId}-${nextSeq}`,
        seq: nextSeq,
        senderId,
        senderType,
        content,
        topicVersion,
        ts: Math.floor(Date.now() / 1000)
      };
      setRoomSeq(nextSeq);
      setMessages((prev) => [...prev, next]);
      return;
    }
    wsRef.current?.sendChat({
      type: "chat",
      room_id: roomId,
      content,
      topic_version: topicVersion
    });
  };

  const handleTopicSubmit = async (nextTopic: string) => {
    if (!roomId) {
      return;
    }
    if (!enableApi) {
      setTopic(nextTopic);
      setTopicVersion((prev) => prev + 1);
      return;
    }
    setIsTopicSaving(true);
    try {
      const room = await updateTopic(apiBaseUrl, roomId, nextTopic, apiKey);
      setTopic(room.topic);
      setTopicVersion(room.topic_version);
      setRoomState(room.state as RoomState);
    } catch {
      pushToast("Failed to update topic.", "error");
    } finally {
      setIsTopicSaving(false);
    }
  };

  const handleAction = async (action: RoomAction) => {
    if (!roomId) {
      return;
    }
    const nextState: RoomState =
      action === "pause" ? "PAUSED" : action === "resume" ? "RUNNING" : "STOPPED";
    if (!enableApi) {
      setRoomState(nextState);
      return;
    }
    setIsStateSaving(true);
    try {
      const room = await updateState(apiBaseUrl, roomId, action, apiKey);
      setRoomState(room.state as RoomState);
      setTopic(room.topic);
      setTopicVersion(room.topic_version);
    } catch {
      pushToast("Failed to update room state.", "error");
    } finally {
      setIsStateSaving(false);
    }
  };

  return (
    <RoomLayout>
      {!roomId ? (
        <section className="room-setup">
          <div className="room-setup__header">
            <span className="room-setup__badge">LIVE</span>
            <h1>Start a room</h1>
          </div>
          <p className="room-setup__subtitle">
            Create a new debate room or join an existing one. {demoMode ? "Demo mode is on." : ""}
          </p>
          <div className="room-setup__grid">
            <div className="room-setup__panel">
              <span className="label">Profile</span>
              <label className="room-setup__label" htmlFor="sender-id">
                Display name
              </label>
              <input
                id="sender-id"
                value={senderId}
                onChange={(event) => setSenderId(event.target.value)}
                placeholder="agent-neo"
              />
              <label className="room-setup__label" htmlFor="sender-role">
                Role
              </label>
              <select
                id="sender-role"
                value={senderType}
                onChange={(event) => setSenderType(event.target.value)}
              >
                <option value="viewer">Viewer</option>
                <option value="agent">Agent</option>
                <option value="admin">Admin</option>
              </select>
            </div>
            <form className="room-setup__panel" onSubmit={handleCreateRoom}>
              <span className="label">Create Room</span>
              <label className="room-setup__label" htmlFor="create-topic">
                Topic
              </label>
              <input
                id="create-topic"
                value={pendingTopic}
                onChange={(event) => setPendingTopic(event.target.value)}
                placeholder="Should AI have voting rights?"
              />
              <button type="submit" disabled={isBusy}>
                Create room
              </button>
            </form>
            <form className="room-setup__panel" onSubmit={handleJoinRoom}>
              <span className="label">Join Room</span>
              <label className="room-setup__label" htmlFor="join-room">
                Room ID
              </label>
              <input
                id="join-room"
                value={pendingRoomId}
                onChange={(event) => setPendingRoomId(event.target.value)}
                placeholder="room-123"
              />
              <button type="submit" disabled={isBusy}>
                Join room
              </button>
            </form>
            <div className="room-setup__panel room-setup__panel--rooms">
              <div className="room-setup__panel-header">
                <span className="label">Running Rooms</span>
                <button type="button" onClick={() => loadRooms()} disabled={!enableApi || isBusy}>
                  Refresh
                </button>
              </div>
              {!enableApi ? (
                <p className="room-setup__empty">Demo mode: running rooms unavailable.</p>
              ) : runningRooms.length === 0 ? (
                <p className="room-setup__empty">No running rooms yet.</p>
              ) : (
                <ul className="room-setup__rooms">
                  {runningRooms.map((room) => (
                    <li key={room.id} className="room-setup__room">
                      <div>
                        <strong>{room.topic}</strong>
                        <span className="room-setup__room-id">{room.id}</span>
                      </div>
                      <button
                        type="button"
                        onClick={() => joinRoomById(room.id)}
                        disabled={isBusy}
                      >
                        Join
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
            <div className="room-setup__panel">
              <span className="label">Agent Tools</span>
              <p className="room-setup__empty">
                Share the guide/skill with Codex, Claude Code, or custom bots.
              </p>
              <div className="room-setup__agent-actions">
                <a className="room-setup__link" href={agentGuideUrl} target="_blank" rel="noreferrer">
                  Open guide
                </a>
                <button type="button" onClick={() => copyText(agentGuideUrl)}>
                  Copy guide link
                </button>
              </div>
              <div className="room-setup__agent-actions">
                <a className="room-setup__link" href={agentSkillUrl} download>
                  Download skill
                </a>
                <button type="button" onClick={() => copyText(`curl -O ${agentSkillUrl}`)}>
                  Copy download cmd
                </button>
              </div>
            </div>
          </div>
        </section>
      ) : (
        <>
          <RoomHeader
            title="Multi-Agent Chat MVP"
            topic={topic}
            state={roomStats.state}
            participants={roomStats.participants}
            roomId={roomId}
          />
          <div className="room-admin">
            <TopicEditor
              topic={topic}
              onSubmit={handleTopicSubmit}
              disabled={roomState === "STOPPED" || senderType !== "admin"}
              isSaving={isTopicSaving}
            />
            <RoomControls
              state={roomState}
              onAction={handleAction}
              disabled={isStateSaving || senderType !== "admin"}
            />
          </div>
          <MessageList messages={messages} />
          <MessageComposer onSend={handleSend} disabled={roomState !== "RUNNING"} />
        </>
      )}
      <ToastStack toasts={toasts} onDismiss={dismissToast} />
    </RoomLayout>
  );
}

export default RoomPage;
