type RoomState = "RUNNING" | "PAUSED" | "STOPPED";
type RoomAction = "pause" | "resume" | "stop";

interface RoomControlsProps {
  state: RoomState;
  onAction: (action: RoomAction) => void;
  disabled?: boolean;
}

function RoomControls({ state, onAction, disabled = false }: RoomControlsProps) {
  return (
    <section className="room-controls">
      <div className="room-controls__header">
        <span className="label">Admin Controls</span>
        <span className={`pill room-controls__state room-controls__state--${state.toLowerCase()}`}>{state}</span>
      </div>
      <div className="room-controls__actions">
        {state === "RUNNING" && (
          <button type="button" onClick={() => onAction("pause")} disabled={disabled}>
            Pause
          </button>
        )}
        {state === "PAUSED" && (
          <button type="button" onClick={() => onAction("resume")} disabled={disabled}>
            Resume
          </button>
        )}
        {state !== "STOPPED" ? (
          <button type="button" className="room-controls__stop" onClick={() => onAction("stop")} disabled={disabled}>
            Stop
          </button>
        ) : (
          <span className="room-controls__hint">Room has been stopped.</span>
        )}
      </div>
    </section>
  );
}

export type { RoomAction, RoomState };
export default RoomControls;
