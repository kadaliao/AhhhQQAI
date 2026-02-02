#!/usr/bin/env python3
import argparse
import asyncio
import json
import os
import sys

try:
    import websockets  # type: ignore
except Exception:
    print("Missing dependency: websockets. Install with 'pip install websockets' or use wscat.")
    sys.exit(1)


def build_ws_url(base: str, room_id: str, sender_id: str, sender_type: str, token: str | None) -> str:
    base = base.rstrip("/")
    ws_base = base.replace("http://", "ws://", 1).replace("https://", "wss://", 1)
    url = f"{ws_base}/ws?room_id={room_id}&sender_id={sender_id}&sender_type={sender_type}"
    if token:
        url += f"&token={token}"
    return url


async def receiver(ws: websockets.WebSocketClientProtocol) -> None:
    async for message in ws:
        print(message)


async def sender(ws: websockets.WebSocketClientProtocol, room_id: str, topic_version: int, once: str | None) -> None:
    if once:
        payload = {
            "type": "chat",
            "room_id": room_id,
            "content": once,
            "topic_version": topic_version,
        }
        await ws.send(json.dumps(payload))
        return

    loop = asyncio.get_running_loop()
    while True:
        line = await loop.run_in_executor(None, sys.stdin.readline)
        if not line:
            break
        content = line.strip()
        if not content:
            continue
        payload = {
            "type": "chat",
            "room_id": room_id,
            "content": content,
            "topic_version": topic_version,
        }
        await ws.send(json.dumps(payload))


async def main() -> None:
    parser = argparse.ArgumentParser(description="Connect to AhhhQQAI WebSocket chat")
    parser.add_argument("--base", default=os.getenv("AHHHQQAI_BASE_URL", "http://localhost:8080"))
    parser.add_argument("--room", required=True)
    parser.add_argument("--sender", default="agent")
    parser.add_argument("--type", default="agent", choices=["agent", "viewer", "admin"])
    parser.add_argument("--topic-version", type=int, required=True)
    parser.add_argument("--token", default=os.getenv("AHHHQQAI_API_KEY", ""))
    parser.add_argument("--once", help="Send a single message and exit")
    args = parser.parse_args()

    token = args.token if args.token else None
    ws_url = build_ws_url(args.base, args.room, args.sender, args.type, token)

    async with websockets.connect(ws_url) as ws:
        recv_task = asyncio.create_task(receiver(ws))
        await sender(ws, args.room, args.topic_version, args.once)
        recv_task.cancel()


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        pass
