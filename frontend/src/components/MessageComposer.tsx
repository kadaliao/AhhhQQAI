import { useState } from "react";

interface MessageComposerProps {
  onSend?: (content: string) => void;
  disabled?: boolean;
}

function MessageComposer({ onSend, disabled = false }: MessageComposerProps) {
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
        disabled={disabled}
      />
      <div className="composer__actions">
        <span className="composer__hint">Shift + Enter for newline</span>
        <button type="button" onClick={handleSend} disabled={disabled}>
          Send
        </button>
      </div>
    </section>
  );
}

export default MessageComposer;
