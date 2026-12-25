#!/usr/bin/env python3
"""Validate the accepted ARCH-003 browser authentication/session decision."""

from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[1]
ADR = ROOT / "docs" / "adr" / "0003-browser-authentication-session-topology.md"
INDEX = ROOT / "docs" / "adr" / "README.md"
README = ROOT / "README.md"

REQUIRED_TEXT = (
    "# ADR-0003: Browser Authentication and Session Topology",
    "**Status:** Accepted",
    "**Related backlog task:** ARCH-003",
    "same-origin reverse proxy",
    "https://antrein.localhost",
    "https://staging.antrein.example",
    "https://antrein.example",
    "`/api/v1`",
    "`__Host-antrein-access`",
    "`__Secure-antrein-refresh`",
    "`__Host-antrein-csrf`",
    "`__Host-antrein-preauth`",
    "`Secure`",
    "`HttpOnly`",
    "`SameSite=Lax`",
    "Domain attribute is omitted",
    "15 minutes",
    "30 minutes",
    "12 hours",
    "256 bits",
    "HMAC-SHA-256",
    "No JWT",
    "localStorage",
    "`POST /api/v1/auth/refresh`",
    "refresh-token reuse",
    "revokes the entire session family",
    "`X-CSRF-Token`",
    "signed double-submit",
    "exact `Origin`",
    "`Sec-Fetch-Site: same-origin`",
    "CORS is disabled",
    "`Access-Control-Allow-Origin`",
    "`cache: no-store`",
    "logout",
    "password",
    "role",
    "User disable/delete",
    "local, staging, and production",
    "## Rejected alternatives",
    "## Consequences",
    "## Verification sources",
)

REQUIRED_ENDPOINTS = (
    "GET /api/v1/auth/csrf",
    "POST /api/v1/auth/login",
    "POST /api/v1/auth/refresh",
    "POST /api/v1/auth/logout",
    "POST /api/v1/auth/logout-all",
    "GET /api/v1/auth/session",
)


def fail(message: str) -> None:
    print(f"ARCH-003 validation failed: {message}", file=sys.stderr)
    raise SystemExit(1)


def main() -> None:
    if not ADR.is_file():
        fail("missing docs/adr/0003-browser-authentication-session-topology.md")

    text = ADR.read_text(encoding="utf-8")
    for required in REQUIRED_TEXT + REQUIRED_ENDPOINTS:
        if required not in text:
            fail(f"ADR is missing required decision text: {required}")

    if re.search(r"\b(Domain=|SameSite=None|Access-Control-Allow-Origin:\s*\*)", text):
        fail("ADR contains a prohibited broad cookie/CORS configuration")

    if not INDEX.is_file():
        fail("missing docs/adr/README.md")
    index = INDEX.read_text(encoding="utf-8")
    if "[ADR-0003](0003-browser-authentication-session-topology.md)" not in index:
        fail("ADR index does not link ADR-0003")

    if not README.is_file():
        fail("missing README.md")
    readme = README.read_text(encoding="utf-8")
    if "docs/adr/0003-browser-authentication-session-topology.md" not in readme:
        fail("README does not link ADR-0003")

    print("ARCH-003 ADR validation passed")


if __name__ == "__main__":
    main()
