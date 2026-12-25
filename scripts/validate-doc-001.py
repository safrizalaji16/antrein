#!/usr/bin/env python3
"""Validate the approved DOC-001 queue operating policy matrix."""

from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[1]
POLICY = ROOT / "docs/product-decisions/queue-policies.md"


def fail(message: str) -> None:
    raise SystemExit(f"DOC-001 validation failed: {message}")


if not POLICY.is_file():
    fail("missing docs/product-decisions/queue-policies.md")

text = POLICY.read_text(encoding="utf-8")

if "**Status:** Approved" not in text:
    fail("queue policy matrix is not approved by the product/operations decision-maker")

required_sections = [
    "## Decision authority",
    "## Policy summary",
    "## Booking horizon and cutoff",
    "## Check-in mechanism and window",
    "## Lateness and arrival outcome",
    "## Call, recall, skip, restore, and no-show",
    "## Priority eligibility and call order",
    "## Cancellation and capacity restoration",
    "## Online and walk-in capacity",
    "## Configuration ownership and overrides",
    "## Policy snapshot and audit contract",
    "## Decision table by transition",
    "## Acceptance examples",
    "## Approval",
]
for section in required_sections:
    if section not in text:
        fail(f"missing required section: {section}")

required_text = [
    "DOC-001",
    "`QUEUE_POLICY_V1`",
    "location IANA timezone",
    "7 calendar days",
    "30 minutes before",
    "0 through 30 days",
    "0 through 240 minutes",
    "rotating signed on-site QR",
    "staff-assisted check-in",
    "Static location codes are disabled",
    "five minutes",
    "60 minutes before",
    "15 minutes after",
    "never moves earlier",
    "`CHECK_IN_WINDOW_EXPIRED`",
    "three total calls",
    "60 seconds apart",
    "within five minutes",
    "one restore cycle",
    "15 minutes",
    "two calls",
    "repeated skip is not allowed",
    "`NO_SHOW`",
    "`EXPIRED`",
    "FIFO by `booked_at`",
    "Priority is disabled",
    "Manual reordering is prohibited",
    "`SHARED`",
    "online and walk-in",
    "registration is still open",
    "No-show, expiry, completion, skip, and service start never restore capacity",
    "Admin",
    "Supervisor",
    "Officer",
    "mandatory reason",
    "policy version snapshot",
    "no retroactive change",
]
for item in required_text:
    if item not in text:
        fail(f"missing required policy text: {item}")

for marker in ["TBD", "TO BE DECIDED", "Status:** Proposed", "illustrative default"]:
    if marker in text:
        fail(f"unresolved or non-approved marker remains: {marker}")

if not re.search(r"BOOKED.*CHECKED_IN.*check-in", text, re.I | re.S):
    fail("BOOKED to CHECKED_IN behavior is not explicit")
if not re.search(r"CALLED\s*->\s*SKIPPED", text, re.I):
    fail("CALLED to SKIPPED behavior is not explicit")
if not re.search(r"SKIPPED.*NO_SHOW.*15 minutes", text, re.I | re.S):
    fail("SKIPPED to NO_SHOW behavior is not explicit")
if not re.search(r"CANCELLED.*capacity.*registration is still open", text, re.I | re.S):
    fail("cancellation capacity restoration behavior is not explicit")

print("DOC-001 queue policy validation passed")
