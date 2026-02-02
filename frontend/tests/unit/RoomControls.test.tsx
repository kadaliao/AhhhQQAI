import { fireEvent, render, screen } from "@testing-library/react";
import RoomControls from "../../src/components/RoomControls";

describe("RoomControls", () => {
  it("renders pause/stop actions when running", () => {
    const onAction = vi.fn();
    render(<RoomControls state="RUNNING" onAction={onAction} />);

    const pause = screen.getByRole("button", { name: /pause/i });
    const stop = screen.getByRole("button", { name: /stop/i });
    expect(pause).toBeTruthy();
    expect(stop).toBeTruthy();
    expect(screen.queryByRole("button", { name: /resume/i })).toBeNull();

    fireEvent.click(pause);
    fireEvent.click(stop);

    expect(onAction).toHaveBeenCalledWith("pause");
    expect(onAction).toHaveBeenCalledWith("stop");
  });

  it("renders resume/stop actions when paused", () => {
    const onAction = vi.fn();
    render(<RoomControls state="PAUSED" onAction={onAction} />);

    const resume = screen.getByRole("button", { name: /resume/i });
    const stop = screen.getByRole("button", { name: /stop/i });
    expect(resume).toBeTruthy();
    expect(stop).toBeTruthy();

    fireEvent.click(resume);
    expect(onAction).toHaveBeenCalledWith("resume");
  });
});
