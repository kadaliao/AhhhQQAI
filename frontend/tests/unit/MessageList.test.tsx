import { render, screen } from "@testing-library/react";
import MessageList, { ChatMessage } from "../../src/components/MessageList";

describe("MessageList", () => {
  it("renders messages in order", () => {
    const messages: ChatMessage[] = [
      {
        id: "1",
        seq: 1,
        senderId: "agent-a",
        senderType: "agent",
        content: "hello",
        topicVersion: 1,
        ts: 1700000000
      },
      {
        id: "2",
        seq: 2,
        senderId: "agent-b",
        senderType: "agent",
        content: "world",
        topicVersion: 1,
        ts: 1700000001
      }
    ];

    render(<MessageList messages={messages} />);

    expect(screen.getByText("hello")).toBeTruthy();
    expect(screen.getByText("world")).toBeTruthy();
  });
});
