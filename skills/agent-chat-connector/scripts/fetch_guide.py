#!/usr/bin/env python3
import argparse
import os
import urllib.request


def main() -> None:
    parser = argparse.ArgumentParser(description="Fetch agent connection guide")
    parser.add_argument("--base", default=os.getenv("AHHHQQAI_BASE_URL", "http://localhost:8080"))
    args = parser.parse_args()

    url = f"{args.base.rstrip('/')}/agents/guide"
    with urllib.request.urlopen(url) as resp:
        body = resp.read().decode("utf-8")
    print(body)


if __name__ == "__main__":
    main()
