#!/usr/bin/env python3
"""Validate ADR-0005's free interim baseline or ARCH-005 production completion gate."""

from pathlib import Path
import argparse
import re

ROOT = Path(__file__).resolve().parents[1]
ADR = ROOT / "docs/adr/0005-free-local-development-and-deferred-production.md"
DEFERRED = ROOT / "docs/proposals/arch-005-aws-jakarta-production.md"
README = ROOT / "README.md"
INDEX = ROOT / "docs/adr/README.md"
TASK = ROOT / "TASK.md"


def fail(message: str) -> None:
    raise SystemExit(f"ARCH-005 validation failed: {message}")


parser = argparse.ArgumentParser()
parser.add_argument(
    "--interim",
    action="store_true",
    help="validate the accepted USD 0 non-production baseline while production remains blocked",
)
args = parser.parse_args()

if not ADR.is_file():
    fail("missing docs/adr/0005-free-local-development-and-deferred-production.md")
if not DEFERRED.is_file():
    fail("missing preserved deferred AWS production proposal")

text = ADR.read_text(encoding="utf-8")
deferred = DEFERRED.read_text(encoding="utf-8")
task = TASK.read_text(encoding="utf-8") if TASK.is_file() else ""

if "**Status:** Accepted for non-production development only" not in text:
    fail("interim ADR is not explicitly limited to accepted non-production development")

sections = [
    "## Context",
    "## Decision",
    "## Free baseline matrix",
    "## Cost controls",
    "## Environment, data, and access boundaries",
    "## Why free providers are not approved for production",
    "## Unresolved production decision",
    "## Verification",
    "## Consequences",
    "## Sources",
    "## Approval record",
]
for section in sections:
    if section not in text:
        fail(f"missing section: {section}")

required = [
    "USD 0 non-production baseline",
    "Local Docker Compose",
    "PostgreSQL 18",
    "Redis disabled",
    "synthetic fixtures only",
    "GitHub Actions",
    "GitHub Container Registry (GHCR)",
    "included free allocation",
    "Do not configure a payment method",
    "Do not provision AWS",
    "Do not claim availability",
    "public staging/production providers",
    "No public endpoint",
    "Production | **Deferred/unapproved**",
    "no overage authorization",
    "bind to loopback by default",
    "no production/customer secrets",
    "not represented as centralized observability",
    "not a durable backup",
    "ARCH-005 is **Blocked**",
    "no pilot/customer launch is authorized",
    "99.5%",
    "RPO",
    "RTO",
    "managed PostgreSQL",
    "operations/platform",
    "security/privacy",
    "database recovery",
    "Finance",
    "Local Docker Compose + GitHub Actions/GHCR gratis; tanpa deployment publik dulu",
]
for item in required:
    if item.lower() not in text.lower():
        fail(f"missing required interim decision text: {item}")

matrix_rows = [
    "Application runtime",
    "PostgreSQL",
    "Redis",
    "Container build",
    "CI",
    "Container registry",
    "Secrets",
    "Logs/error diagnosis",
    "Metrics",
    "Backup",
    "Public DNS/TLS/WAF",
    "Staging",
    "Production",
]
for row in matrix_rows:
    if not re.search(rf"\|\s*{re.escape(row)}\s*\|", text):
        fail(f"free baseline matrix is missing: {row}")

researched = [
    "OCI Always Free",
    "Aiven PostgreSQL Free",
    "Supabase Free",
    "Render Free",
    "AWS Free Plan",
    "Google Cloud Free",
    "Vercel Hobby",
    "Neon Free",
]
for option in researched:
    if not re.search(rf"\|\s*{re.escape(option)}[^|]*\|", text):
        fail(f"free-provider assessment is missing: {option}")

sources = [
    "https://docs.github.com/billing/managing-billing-for-github-actions/about-billing-for-github-actions",
    "https://docs.github.com/en/billing/concepts/product-billing/github-packages",
    "https://www.oracle.com/cloud/free/faq/",
    "https://aiven.io/docs/products/postgresql/concepts/pg-free-tier",
    "https://supabase.com/docs/guides/deployment/going-into-prod",
    "https://render.com/docs/free",
    "https://aws.amazon.com/free/free-tier-faqs/",
    "https://cloud.google.com/free",
    "https://vercel.com/docs/plans/hobby",
    "https://neon.com/docs/introduction/regions",
]
for source in sources:
    if source not in text:
        fail(f"missing source: {source}")

if "**Status:** Deferred on 2026-08-02 — not authoritative" not in deferred:
    fail("AWS production proposal is not explicitly deferred/non-authoritative")
if "**Status:** Blocked" not in task.partition("**ARCH-005 —")[2].partition("\n- [")[0]:
    fail("TASK.md does not keep ARCH-005 Blocked")
foundation = re.search(r"^\| Foundation \| 30 \| (\d+) \| (\d+) \| (\d+) \| (\d+) \|$", task, flags=re.MULTILINE)
if not foundation or int(foundation.group(3)) < 1:
    fail("Foundation status summary does not include blocked ARCH-005")
blocked_total = re.search(r"^- \*\*Blocked tasks:\*\* (\d+)$", task, flags=re.MULTILINE)
if not blocked_total or int(blocked_total.group(1)) < 1:
    fail("final backlog totals do not include blocked ARCH-005")
if not README.is_file() or "0005-free-local-development-and-deferred-production.md" not in README.read_text(encoding="utf-8"):
    fail("root README does not link interim ADR-0005")
if not INDEX.is_file() or "0005-free-local-development-and-deferred-production.md" not in INDEX.read_text(encoding="utf-8"):
    fail("ADR index does not link interim ADR-0005")

if args.interim:
    print("ARCH-005 interim free-local baseline validation passed; production remains blocked")
else:
    fail("production providers, SLA, managed PostgreSQL, backups, observability, RPO/RTO, ownership, and budget remain unresolved")
