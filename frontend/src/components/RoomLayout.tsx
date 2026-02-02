import type { ReactNode } from "react";

interface RoomLayoutProps {
  children: ReactNode;
}

function RoomLayout({ children }: RoomLayoutProps) {
  return (
    <div className="room-shell">
      <div className="room-shell__glow" />
      <div className="room-shell__card">{children}</div>
    </div>
  );
}

export default RoomLayout;
