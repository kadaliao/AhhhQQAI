import { useEffect, useState, type FormEvent } from "react";

interface TopicEditorProps {
  topic: string;
  onSubmit: (topic: string) => void;
  disabled?: boolean;
  isSaving?: boolean;
}

function TopicEditor({ topic, onSubmit, disabled = false, isSaving = false }: TopicEditorProps) {
  const [draft, setDraft] = useState(topic);

  useEffect(() => {
    setDraft(topic);
  }, [topic]);

  const trimmed = draft.trim();
  const canSubmit = trimmed.length > 0 && trimmed !== topic && !disabled && !isSaving;

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!canSubmit) {
      return;
    }
    onSubmit(trimmed);
  };

  return (
    <form className="topic-editor" onSubmit={handleSubmit}>
      <div className="topic-editor__header">
        <span className="label">Topic Control</span>
        {isSaving ? <span className="topic-editor__status">Updating…</span> : null}
      </div>
      <div className="topic-editor__controls">
        <input
          value={draft}
          onChange={(event) => setDraft(event.target.value)}
          disabled={disabled || isSaving}
          aria-label="Edit topic"
        />
        <button type="submit" disabled={!canSubmit}>
          Update topic
        </button>
      </div>
    </form>
  );
}

export default TopicEditor;
