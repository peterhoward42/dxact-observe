#!/usr/bin/env python3
"""Smoke-check a running dxact-observe service against a base URL.

Non-mutating preflight (--preflight) covers GET /, GET /api/events, and
OPTIONS /. Full mode posts valid and invalid envelopes and checks persistence;
it is allowed only against loopback hosts so production ingest is not exercised
from generic remote smoke.
"""

from __future__ import annotations

import argparse
import json
import sys
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from typing import Any
from uuid import uuid4


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Smoke-check a dxact-observe service.",
    )
    parser.add_argument(
        "--base-url",
        required=True,
        help="Service origin, for example http://127.0.0.1:8080",
    )
    parser.add_argument(
        "--preflight",
        action="store_true",
        help="Run only non-mutating checks (GET and OPTIONS).",
    )
    parser.add_argument(
        "--origin",
        default="http://127.0.0.1:5173",
        help="Origin header for CORS OPTIONS and POST checks.",
    )
    return parser.parse_args()


def join_url(base: str, path: str) -> str:
    return base.rstrip("/") + path


def is_loopback_base_url(base: str) -> bool:
    parsed = urllib.parse.urlparse(base)
    if parsed.scheme not in ("http", "https"):
        return False
    host = (parsed.hostname or "").lower()
    return host in ("localhost", "127.0.0.1", "::1")


def request(
    method: str,
    url: str,
    *,
    headers: dict[str, str] | None = None,
    body: bytes | None = None,
) -> tuple[int, dict[str, str], bytes]:
    req = urllib.request.Request(url, data=body, method=method)
    for key, value in (headers or {}).items():
        req.add_header(key, value)
    try:
        with urllib.request.urlopen(req, timeout=30) as response:
            raw_headers = {
                key.lower(): value for key, value in response.headers.items()
            }
            return response.getcode(), raw_headers, response.read()
    except urllib.error.HTTPError as err:
        raw_headers = {key.lower(): value for key, value in err.headers.items()}
        return err.code, raw_headers, err.read()


def require(condition: bool, message: str) -> None:
    if not condition:
        raise AssertionError(message)


def check_get_ui(base: str) -> None:
    status, headers, body = request("GET", join_url(base, "/"))
    require(status == 200, f"GET /: status {status}, want 200")
    content_type = headers.get("content-type", "")
    require(
        "text/html" in content_type,
        f"GET /: content-type {content_type!r}, want text/html",
    )
    require(b"<html" in body.lower(), "GET /: body is not HTML")


def check_get_events(base: str) -> list[dict[str, Any]]:
    status, headers, body = request("GET", join_url(base, "/api/events"))
    require(status == 200, f"GET /api/events: status {status}, want 200")
    content_type = headers.get("content-type", "")
    require(
        "application/json" in content_type,
        f"GET /api/events: content-type {content_type!r}, want JSON",
    )
    payload = json.loads(body.decode("utf-8"))
    require(isinstance(payload, list), "GET /api/events: body is not a list")
    return payload


def check_options(base: str, origin: str) -> None:
    status, headers, _ = request(
        "OPTIONS",
        join_url(base, "/"),
        headers={
            "Origin": origin,
            "Access-Control-Request-Method": "POST",
        },
    )
    require(status == 204, f"OPTIONS /: status {status}, want 204")
    allow_origin = headers.get("access-control-allow-origin", "")
    require(
        allow_origin == origin,
        f"OPTIONS /: allow-origin {allow_origin!r}, want {origin!r}",
    )


def valid_envelope() -> dict[str, Any]:
    return {
        "time": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
        "type": "Application opened",
        "proxy_user_id": str(uuid4()),
        "schema_version": 1,
        "params": {
            "experience": "editor",
            "arrival": "plain",
        },
    }


def check_invalid_post(base: str, origin: str) -> None:
    body = json.dumps({"type": "not-a-valid-envelope"}).encode("utf-8")
    status, _, _ = request(
        "POST",
        join_url(base, "/"),
        headers={
            "Content-Type": "application/json",
            "Origin": origin,
        },
        body=body,
    )
    require(status == 400, f"invalid POST /: status {status}, want 400")


def check_valid_post_and_persistence(base: str, origin: str) -> None:
    before = check_get_events(base)
    envelope = valid_envelope()
    body = json.dumps(envelope).encode("utf-8")
    status, _, _ = request(
        "POST",
        join_url(base, "/"),
        headers={
            "Content-Type": "application/json",
            "Origin": origin,
        },
        body=body,
    )
    require(status == 204, f"valid POST /: status {status}, want 204")

    after = check_get_events(base)
    require(
        len(after) == len(before) + 1,
        f"persistence: event count {len(after)}, want {len(before) + 1}",
    )
    proxy_ids = {item.get("proxy_user_id") for item in after}
    require(
        envelope["proxy_user_id"] in proxy_ids,
        "persistence: posted proxy_user_id missing from /api/events",
    )


def main() -> int:
    args = parse_args()
    base = args.base_url.strip()
    if not base:
        print("error: --base-url must be non-empty", file=sys.stderr)
        return 2

    if not args.preflight and not is_loopback_base_url(base):
        print(
            "error: mutating smoke requires a loopback base URL "
            "(use --preflight for remote services)",
            file=sys.stderr,
        )
        return 2

    try:
        check_get_ui(base)
        check_get_events(base)
        check_options(base, args.origin)
        if not args.preflight:
            check_invalid_post(base, args.origin)
            check_valid_post_and_persistence(base, args.origin)
    except Exception as err:  # noqa: BLE001 - surface any smoke failure
        print(f"smoke failed: {err}", file=sys.stderr)
        return 1

    mode = "preflight" if args.preflight else "full"
    print(f"smoke ok ({mode}) against {base}")
    return 0


if __name__ == "__main__":
    sys.exit(main())