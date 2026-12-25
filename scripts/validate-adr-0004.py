#!/usr/bin/env python3
"""Validate the accepted ARCH-004 SSE/Redis architecture decision."""

from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[1]
ADR = ROOT / "docs/adr/0004-sse-realtime-and-redis-scope.md"
INDEX = ROOT / "docs/adr/README.md"
README = ROOT / "README.md"


def fail(message: str) -> None:
    raise SystemExit(f"ARCH-004 validation failed: {message}")


if not ADR.is_file():
    fail("missing docs/adr/0004-sse-realtime-and-redis-scope.md")

text = ADR.read_text(encoding="utf-8")
index = INDEX.read_text(encoding="utf-8") if INDEX.is_file() else ""
readme = README.read_text(encoding="utf-8") if README.is_file() else ""

required_sections = [
    "## Context and constraints",
    "## Decision",
    "## Transport and endpoint contract",
    "## Event contract and authoritative-state rule",
    "## Replay and reconnect contract",
    "## Polling fallback and five-second target",
    "## PostgreSQL outbox and delivery flow",
    "## Redis launch scope",
    "## Redis outage behavior",
    "## Security, privacy, and resource controls",
    "## Failure matrix",
    "## Verification requirements",
    "## Alternatives considered",
    "## Consequences",
    "## References",
]
for section in required_sections:
    if section not in text:
        fail(f"ADR is missing required section: {section}")

required_text = [
    "**Status:** Accepted",
    "**Date:** 2026-08-02",
    "ARCH-004",
    "Server-Sent Events (SSE)",
    "REST remains the only mutation transport",
    "`GET /api/v1/queues/{publicId}/events`",
    "`GET /api/v1/staff/realtime?locationId=...`",
    "`GET /api/v1/displays/{locationCode}/events`",
    "`Content-Type: text/event-stream; charset=utf-8`",
    "`Cache-Control: no-cache, no-transform`",
    "`http.Flusher`",
    "HTTP/2",
    "buffering and transformation disabled",
    "`id`",
    "`event`",
    "`data`",
    "notification hint",
    "PostgreSQL remains authoritative",
    "transactional outbox",
    "`Last-Event-ID`",
    "15 minutes",
    "500 events",
    "`reconcile.required`",
    "immediate authoritative REST refetch",
    "15-second heartbeat",
    "1, 2, 4, 8, then 15 seconds",
    "20% jitter",
    "3-second polling",
    "`ETag`",
    "`If-None-Match`",
    "five-second update target",
    "Redis is not required for the initial launch",
    "`REDIS_ENABLED=false`",
    "one active realtime-serving Go API replica",
    "horizontal realtime fan-out",
    "Redis Pub/Sub",
    "at-most-once",
    "SSE endpoint returns `503 REALTIME_DEGRADED`",
    "queue mutations continue",
    "three-second polling",
    "never stores authoritative queue state",
    "must not provide distributed locks",
    "No personally identifiable information",
    "same-origin",
    "access expiry",
    "connection limits",
    "WebSocket",
    "PostgreSQL `LISTEN/NOTIFY`",
]
for item in required_text:
    if item not in text:
        fail(f"ADR is missing required decision text: {item}")

for phrase in [
    "WebSocket is selected",
    "Redis is required for the initial launch",
    "Redis is authoritative",
    "SSE events are authoritative",
]:
    if phrase in text:
        fail(f"ADR contains prohibited architecture statement: {phrase}")

if not re.search(r"event ID.*scope version.*occurred-at", text, re.I | re.S):
    fail("event envelope must carry event ID, scope version, and occurred-at time")
if not re.search(r"unknown.*expired.*Last-Event-ID.*reconcile\.required", text, re.I | re.S):
    fail("unknown/expired replay cursors must require reconciliation")
if not re.search(r"Redis.*outage.*PostgreSQL", text, re.I | re.S):
    fail("Redis-outage behavior must preserve PostgreSQL authority")
if not re.search(r"public.*ticket.*staff.*location.*display", text, re.I | re.S):
    fail("stream privacy/scoping must cover public ticket, staff location, and display streams")

adr_link = "[ADR-0004](0004-sse-realtime-and-redis-scope.md)"
if adr_link not in index:
    fail("docs/adr/README.md does not index ADR-0004")
if "docs/adr/0004-sse-realtime-and-redis-scope.md" not in readme:
    fail("README.md does not link ADR-0004")

print("ARCH-004 ADR validation passed")
