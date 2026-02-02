import { ChatMessage } from "./MessageList";

interface MessageItemProps {
  message: ChatMessage;
}

function MessageItem({ message }: MessageItemProps) {
  return (
    <article className="message-item">
      <div className="message-item__meta">
        <span className={`pill pill--${message.senderType}`}>{message.senderType}</span>
        <span className="message-item__sender">{message.senderId}</span>
        <span className="message-item__seq">#{message.seq}</span>
      </div>
      <p className="message-item__content">{message.content}</p>
    </article>
  );
}

export default MessageItem;
