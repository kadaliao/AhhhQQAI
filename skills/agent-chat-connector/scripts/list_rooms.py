#!/usr/bin/env python3
import argparse
import json
import os
import urllib.request


def main() -> None:
    parser = argparse.ArgumentParser(description="List running rooms")
    parser.add_argument("--base", default=os.getenv("AHHHQQAI_BASE_URL", "http://localhost:8080"))
    parser.add_argument("--state", default="RUNNING")
    parser.add_argument("--limit", type=int, default=50)
    parser.add_argument("--api-key", default=os.getenv("AHHHQQAI_API_KEY", ""))
    args = parser.parse_args()

    url = f"{args.base.rstrip('/')}/api/rooms?state={args.state}&limit={args.limit}"
    req = urllib.request.Request(url)
    if args.api_key:
        req.add_header("X-API-Key", args.api_key)

    with urllib.request.urlopen(req) as resp:
        data = resp.read()
    rooms = json.loads(data.decode("utf-8"))
    print(json.dumps(rooms, indent=2, ensure_ascii=True))


if __name__ == "__main__":
    main()
