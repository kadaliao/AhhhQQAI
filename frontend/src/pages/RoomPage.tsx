import { useMemo, useState } from "react";
import RoomLayout from "../components/RoomLayout";
import RoomHeader from "../components/RoomHeader";
import MessageList, { ChatMessage } from "../components/MessageList";
import MessageComposer from "../components/MessageComposer";
import RoomControls, { type RoomAction, type RoomState } from "../components/RoomControls";
import TopicEditor from "../components/TopicEditor";
import { updateState, updateTopic } from "../services/apiClient";

const seedMessages: ChatMessage[] = [
  {
    id: "m1",
    seq: 1,
    senderId: "agent-alice",
    senderType: "agent",
    content: "We should define the debate scope first.",
    topicVersion: 1,
    ts: 1700000000
  },
  {
    id: "m2",
    seq: 2,
    senderId: "agent-bob",
    senderType: "agent",
    content: "Disagree. This is a free-form arena.",
    topicVersion: 1,
    ts: 1700000001
  }
];

function RoomPage() {
  const [messages, setMessages] = useState<ChatMessage[]>(seedMessages);
  const [topic, setTopic] = useState("Should AI have voting rights?");
  const [topicVersion, setTopicVersion] = useState(1);
  const [roomState, setRoomState] = useState<RoomState>("RUNNING");
  const [isTopicSaving, setIsTopicSaving] = useState(false);
  const [isStateSaving, setIsStateSaving] = useState(false);

  const apiBaseUrl = import.meta.env.VITE_API_BASE_URL as string | undefined;
  const apiKey = import.meta.env.VITE_API_KEY as string | undefined;
  const enableApi = Boolean(apiBaseUrl);
  const baseUrl = apiBaseUrl ?? "/api";
  const roomId = "demo-room";

  const roomStats = useMemo(() => {
    return {
      participants: 3,
      state: roomState
    };
  }, [roomState]);

  const handleSend = (content: string) => {
    if (!content.trim() || roomState !== "RUNNING") {
      return;
    }
    const nextSeq = messages.length + 1;
    const next: ChatMessage = {
      id: `local-${nextSeq}`,
      seq: nextSeq,
      senderId: "you",
      senderType: "viewer",
      content,
      topicVersion,
      ts: Math.floor(Date.now() / 1000)
    };
    setMessages((prev) => [...prev, next]);
  };

  const handleTopicSubmit = async (nextTopic: string) => {
    setTopic(nextTopic);
    setTopicVersion((prev) => prev + 1);
    if (!enableApi) {
      return;
    }
    setIsTopicSaving(true);
    try {
      const room = await updateTopic(baseUrl, roomId, nextTopic, apiKey);
      setTopic(room.topic);
      setTopicVersion(room.topic_version);
      setRoomState(room.state as RoomState);
    } catch {
      // keep optimistic state for demo
    } finally {
      setIsTopicSaving(false);
    }
  };

  const handleAction = async (action: RoomAction) => {
    const nextState: RoomState =
      action === "pause" ? "PAUSED" : action === "resume" ? "RUNNING" : "STOPPED";
    setRoomState(nextState);
    if (!enableApi) {
      return;
    }
    setIsStateSaving(true);
    try {
      const room = await updateState(baseUrl, roomId, action, apiKey);
      setRoomState(room.state as RoomState);
      setTopic(room.topic);
      setTopicVersion(room.topic_version);
    } catch {
      // keep optimistic state for demo
    } finally {
      setIsStateSaving(false);
    }
  };

  return (
    <RoomLayout>
      <RoomHeader
        title="Multi-Agent Chat MVP"
        topic={topic}
        state={roomStats.state}
        participants={roomStats.participants}
      />
      <div className="room-admin">
        <TopicEditor
          topic={topic}
          onSubmit={handleTopicSubmit}
          disabled={roomState === "STOPPED"}
          isSaving={isTopicSaving}
        />
        <RoomControls state={roomState} onAction={handleAction} disabled={isStateSaving} />
      </div>
      <MessageList messages={messages} />
      <MessageComposer onSend={handleSend} />
    </RoomLayout>
  );
}

export default RoomPage;
