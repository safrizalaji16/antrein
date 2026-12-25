#!/usr/bin/env python3
"""Validate the accepted ARCH-001 backend toolchain decision."""

from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[1]
ADR = ROOT / "docs" / "adr" / "0001-go-backend-toolchain.md"
INDEX = ROOT / "docs" / "adr" / "README.md"

REQUIRED_TEXT = (
    "**Status:** Accepted",
    "Go 1.26.5",
    "`net/http`",
    "`github.com/jackc/pgx/v5` v5.10.0",
    "`github.com/golang-migrate/migrate/v4` v4.19.1",
    "explicit application validation implemented with the Go standard library",
    "`log/slog`",
    "`github.com/google/uuid` v1.6.0",
    "`github.com/testcontainers/testcontainers-go` v0.43.0",
    "PostgreSQL remains authoritative",
    "https://go.dev/dl/",
)

REQUIRED_HEADINGS = (
    "Context",
    "Decision",
    "Approved version matrix",
    "Compatibility and architecture constraints",
    "Rejected alternatives",
    "Consequences",
    "Verification sources",
    "Follow-up",
)


def fail(message: str) -> None:
    print(f"ARCH-001 validation failed: {message}", file=sys.stderr)
    raise SystemExit(1)


def main() -> None:
    if not ADR.is_file():
        fail(f"missing {ADR.relative_to(ROOT)}")
    if not INDEX.is_file():
        fail(f"missing {INDEX.relative_to(ROOT)}")

    text = ADR.read_text(encoding="utf-8")
    index = INDEX.read_text(encoding="utf-8")

    for value in REQUIRED_TEXT:
        if value not in text:
            fail(f"ADR is missing required decision text: {value}")

    headings = set(re.findall(r"^## (.+)$", text, flags=re.MULTILINE))
    missing_headings = [heading for heading in REQUIRED_HEADINGS if heading not in headings]
    if missing_headings:
        fail("ADR is missing headings: " + ", ".join(missing_headings))

    if "[ADR-0001](0001-go-backend-toolchain.md)" not in index:
        fail("ADR index does not link ADR-0001")

    if any(marker in text for marker in ("TBD", "TODO", "PLACEHOLDER")):
        fail("ADR contains an unresolved placeholder")

    print("ARCH-001 ADR validation passed")


if __name__ == "__main__":
    main()
