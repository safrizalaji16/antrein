#!/usr/bin/env python3
"""Validate the approved DOC-003 launch-channel decision."""

from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[1]
DECISION = ROOT / "docs/product-decisions/channels.md"
README = ROOT / "README.md"
INDEX = ROOT / "docs/product-decisions/README.md"


def fail(message: str) -> None:
    raise SystemExit(f"DOC-003 validation failed: {message}")


if not DECISION.is_file():
    fail("missing docs/product-decisions/channels.md")

text = DECISION.read_text(encoding="utf-8")
if "**Status:** Approved" not in text:
    fail("launch-channel matrix is not approved by all required stakeholder roles")

sections = [
    "## Authority and decision boundaries",
    "## Launch scope matrix",
    "## In-page and digital-ticket behavior",
    "## Browser notification mechanism",
    "## Notification events and thresholds",
    "## OTP recovery decision",
    "## QR check-in relationship",
    "## Public-display voice policy",
    "## External channel decision",
    "## Provider, credential, consent, and cost matrix",
    "## Privacy, accessibility, and fallback",
    "## Verification matrix",
    "## Sources",
    "## Approval",
]
for section in sections:
    if section not in text:
        fail(f"missing section: {section}")

required = [
    "`CHANNEL_POLICY_V1`",
    "`Must`",
    "`Should`",
    "`Could`",
    "`Won't`",
    "digital ticket remains authoritative",
    "REST/SSE",
    "Notifications API",
    "ServiceWorkerRegistration.showNotification()",
    "explicit user gesture",
    "secure HTTPS context",
    "default OFF",
    "`default`",
    "`granted`",
    "`denied`",
    "ticket page to remain open",
    "Page Visibility API",
    "no Push API",
    "no Web Push subscription",
    "no VAPID key",
    "five and two tickets ahead",
    "most urgent crossed threshold only",
    "`called`",
    "`skipped`",
    "`cancelled`",
    "`completed`",
    "OTP recovery is not approved for MVP",
    "support-assisted recovery",
    "`QUEUE_POLICY_V1`",
    "rotating signed on-site QR",
    "five minutes",
    "staff-assisted fallback",
    "SpeechSynthesis",
    "`id-ID`",
    "one announcement per unique `call_id`",
    "30 seconds",
    "default OFF per display device",
    "mute",
    "volume",
    "365 days",
    "queue number and counter number only",
    "WhatsApp",
    "SMS",
    "email",
    "not approved for MVP/pilot",
    "zero incremental provider fee",
    "no paid provider",
    "no channel credentials",
    "public token",
    "no customer PII",
    "visual display remains authoritative",
    "unsupported or denied",
    "future policy version",
]
for item in required:
    if item not in text:
        fail(f"missing required decision text: {item}")

for marker in ["TBD", "TO BE DECIDED", "Status:** Proposed", "Approval is pending"]:
    if marker in text:
        fail(f"unresolved marker remains: {marker}")

matrix_rows = [
    "Digital ticket and in-page status",
    "Visual public display",
    "On-site rotating QR check-in",
    "Local browser notification",
    "Public-display voice",
    "Customer OTP recovery",
    "WhatsApp messages",
    "SMS messages",
    "Email messages",
    "Kiosk/printed ticket",
]
for row in matrix_rows:
    if not re.search(rf"\|\s*{re.escape(row)}\s*\|", text):
        fail(f"launch matrix is missing: {row}")

sources = [
    "https://developer.mozilla.org/en-US/docs/Web/API/Notifications_API/Using_the_Notifications_API",
    "https://developer.mozilla.org/en-US/docs/Web/API/Notification/Notification",
    "https://developer.mozilla.org/en-US/docs/Web/API/Page_Visibility_API",
    "https://developer.mozilla.org/en-US/docs/Web/API/Push_API",
    "https://developer.mozilla.org/en-US/docs/Web/API/SpeechSynthesis",
    "https://www.w3.org/WAI/WCAG22/Understanding/audio-control.html",
]
for source in sources:
    if source not in text:
        fail(f"missing source: {source}")

if not README.is_file() or "docs/product-decisions/channels.md" not in README.read_text(encoding="utf-8"):
    fail("root README does not link the approved channel decision")
if not INDEX.is_file() or "channels.md" not in INDEX.read_text(encoding="utf-8"):
    fail("product-decision index does not link the approved channel decision")

print("DOC-003 launch-channel validation passed")
