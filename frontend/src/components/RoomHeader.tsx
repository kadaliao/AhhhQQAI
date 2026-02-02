interface RoomHeaderProps {
  title: string;
  topic: string;
  state: string;
  participants: number;
  roomId?: string;
}

function RoomHeader({ title, topic, state, participants, roomId }: RoomHeaderProps) {
  return (
    <header className="room-header">
      <div className="room-header__title">
        <span className="room-header__badge">LIVE</span>
        <h1>{title}</h1>
      </div>
      <div className="room-header__meta">
        <div className="room-header__meta-item">
          <span className="label">State</span>
          <strong>{state}</strong>
        </div>
        <div className="room-header__meta-item">
          <span className="label">Participants</span>
          <strong>{participants}</strong>
        </div>
        {roomId ? (
          <div className="room-header__meta-item">
            <span className="label">Room ID</span>
            <strong>{roomId}</strong>
          </div>
        ) : null}
      </div>
      <div className="room-header__topic">
        <span className="label">Current Topic</span>
        <div className="room-header__topic-value">{topic}</div>
      </div>
    </header>
  );
}

export default RoomHeader;
