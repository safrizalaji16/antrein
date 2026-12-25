#!/usr/bin/env python3
"""Validate the accepted ARCH-002 frontend toolchain decision."""

from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[1]
ADR = ROOT / "docs" / "adr" / "0002-frontend-toolchain.md"
INDEX = ROOT / "docs" / "adr" / "README.md"
README = ROOT / "README.md"

REQUIRED_TEXT = (
    "**Status:** Accepted",
    "Node.js 24.18.1",
    "pnpm 11.18.0",
    "Next.js 16.2.12",
    "React 19.2.8",
    "Tailwind CSS 4.3.3",
    "TypeScript 6.0.3",
    "ESLint 10.8.0",
    "`@eslint/js` 10.0.1",
    "`@next/eslint-plugin-next` 16.2.12",
    "`typescript-eslint` 8.65.0",
    "`eslint-plugin-react-hooks` 7.1.1",
    "Vitest 4.1.10",
    "React Testing Library 16.3.2",
    "Playwright Test 1.62.1",
    "App Router",
    "`frontend/pnpm-lock.yaml`",
    "pnpm-workspace.yaml",
    "allowBuilds",
    "sharp@0.34.5",
    '`"type": "module"`',
    "Chrome and Edge 111+",
    "Firefox 128+",
    "Safari 16.4+",
    "https://nextjs.org/docs/app/getting-started/installation",
    "https://tailwindcss.com/docs/compatibility",
)

REQUIRED_HEADINGS = (
    "Context",
    "Decision",
    "Approved version matrix",
    "Routing and rendering convention",
    "Lockfile and dependency policy",
    "Canonical commands",
    "Browser-support and test policy",
    "Compatibility constraints",
    "Rejected alternatives",
    "Consequences",
    "Verification sources",
    "Follow-up",
)


def fail(message: str) -> None:
    print(f"ARCH-002 validation failed: {message}", file=sys.stderr)
    raise SystemExit(1)


def main() -> None:
    if not ADR.is_file():
        fail(f"missing {ADR.relative_to(ROOT)}")
    if not INDEX.is_file():
        fail(f"missing {INDEX.relative_to(ROOT)}")
    if not README.is_file():
        fail(f"missing {README.relative_to(ROOT)}")

    text = ADR.read_text(encoding="utf-8")
    index = INDEX.read_text(encoding="utf-8")
    readme = README.read_text(encoding="utf-8")

    for value in REQUIRED_TEXT:
        if value not in text:
            fail(f"ADR is missing required decision text: {value}")

    headings = set(re.findall(r"^## (.+)$", text, flags=re.MULTILINE))
    missing_headings = [heading for heading in REQUIRED_HEADINGS if heading not in headings]
    if missing_headings:
        fail("ADR is missing headings: " + ", ".join(missing_headings))

    if "[ADR-0002](0002-frontend-toolchain.md)" not in index:
        fail("ADR index does not link ADR-0002")
    if "docs/adr/0002-frontend-toolchain.md" not in readme:
        fail("repository README does not link ADR-0002")

    if any(marker in text for marker in ("TBD", "TODO", "PLACEHOLDER")):
        fail("ADR contains an unresolved placeholder")

    print("ARCH-002 ADR validation passed")


if __name__ == "__main__":
    main()
