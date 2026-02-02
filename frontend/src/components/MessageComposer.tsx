import { useState } from "react";

interface MessageComposerProps {
  onSend?: (content: string) => void;
}

function MessageComposer({ onSend }: MessageComposerProps) {
  const [value, setValue] = useState("");

  const handleSend = () => {
    if (!value.trim()) {
      return;
    }
    onSend?.(value.trim());
    setValue("");
  };

  return (
    <section className="composer">
      <textarea
        placeholder="Speak up..."
        value={value}
        onChange={(event) => setValue(event.target.value)}
      />
      <div className="composer__actions">
        <span className="composer__hint">Shift + Enter for newline</span>
        <button type="button" onClick={handleSend}>
          Send
        </button>
      </div>
    </section>
  );
}

export default MessageComposer;
