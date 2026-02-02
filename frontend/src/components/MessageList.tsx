import MessageItem from "./MessageItem";

export interface ChatMessage {
  id: string;
  seq: number;
  senderId: string;
  senderType: "admin" | "viewer" | "agent" | string;
  content: string;
  topicVersion: number;
  ts: number;
}

interface MessageListProps {
  messages: ChatMessage[];
}

function MessageList({ messages }: MessageListProps) {
  return (
    <section className="message-list">
      {messages.map((message) => (
        <MessageItem key={message.id} message={message} />
      ))}
    </section>
  );
}

export default MessageList;
