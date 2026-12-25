#!/usr/bin/env python3
"""Validate the approved DOC-002 privacy and retention policy."""

from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[1]
POLICY = ROOT / "docs/policies/data-retention.md"
README = ROOT / "README.md"
INDEX = ROOT / "docs/policies/README.md"


def fail(message: str) -> None:
    raise SystemExit(f"DOC-002 validation failed: {message}")


if not POLICY.is_file():
    fail("missing docs/policies/data-retention.md")

text = POLICY.read_text(encoding="utf-8")
if "**Status:** Approved" not in text:
    fail("privacy and retention policy is not approved by the legal/organizational owner")

sections = [
    "## Authority, jurisdiction, and limits",
    "## Privacy principles and processing inventory",
    "## Data-class retention schedule",
    "## Customer PII and special-category boundary",
    "## Phone encryption, hashing, and masking",
    "## Public ticket capability lifecycle",
    "## Anonymization and deletion jobs",
    "## Data-subject requests",
    "## Legal hold",
    "## Backup expiry and restore propagation",
    "## Support access and exports",
    "## Security incidents and notification",
    "## Processors, regions, and transfer",
    "## Audit and verification",
    "## Sources",
    "## Approval",
]
for section in sections:
    if section not in text:
        fail(f"missing section: {section}")

required = [
    "`PRIVACY_POLICY_V1`",
    "Indonesia",
    "UU Nomor 27 Tahun 2022",
    "does not certify legal compliance",
    "data minimization",
    "purpose limitation",
    "90 days after terminal status",
    "24 months",
    "36 months",
    "30 days",
    "seven days",
    "24 hours",
    "35 days",
    "seven days of point-in-time recovery",
    "quarterly restore test",
    "legal hold",
    "reviewed every 90 days",
    "AES-256-GCM",
    "HMAC-SHA-256",
    "normalized E.164",
    "managed KMS",
    "separate keys",
    "at least 256 bits",
    "base64url",
    "raw public token is never stored",
    "seven days after terminal status",
    "old token is invalidated immediately",
    "public token alone is insufficient",
    "3 x 24 hours",
    "manual callback",
    "no government-ID copy",
    "daily deletion job",
    "idempotent",
    "irreversible",
    "deletion suppression ledger",
    "reapply deletion",
    "signed download URL",
    "15 minutes",
    "just-in-time",
    "30 minutes",
    "mandatory support case ID",
    "3 x 24 hours after discovery",
    "specific personal data",
    "child data",
    "document uploads are prohibited",
    "no third-party advertising",
    "no customer PII in logs",
    "cell count below 10",
    "Ordinary application roles cannot update or delete audit records",
    "privacy impact assessment",
    "controller",
    "processor",
    "cross-border transfer",
]
for item in required:
    if item not in text:
        fail(f"missing required policy text: {item}")

for marker in ["TBD", "TO BE DECIDED", "Status:** Proposed", "Approval is pending"]:
    if marker in text:
        fail(f"unresolved marker remains: {marker}")

classes = [
    "Customer identity and contact PII",
    "Active and terminal queue tickets",
    "Queue events",
    "Consent/privacy-notice evidence",
    "Audit records",
    "Application and security logs",
    "Aggregate reports",
    "Generated exports",
    "Idempotency records",
    "Outbox and dead letters",
    "Notification content and attempts",
    "Support cases",
    "Internal-user account PII",
    "Database backups",
    "Deletion/request ledger",
]
for data_class in classes:
    if not re.search(rf"\|\s*{re.escape(data_class)}\s*\|", text):
        fail(f"retention table is missing data class: {data_class}")

if "[UU PDP official text](https://jdih.komdigi.go.id/produk_hukum/view/id/832/" not in text:
    fail("missing official UU PDP source")
if "[OWASP Cryptographic Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)" not in text:
    fail("missing OWASP cryptographic-storage source")
if "[OWASP Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html)" not in text:
    fail("missing OWASP logging source")

if not README.is_file() or "docs/policies/data-retention.md" not in README.read_text(encoding="utf-8"):
    fail("root README does not link the approved policy")
if not INDEX.is_file() or "data-retention.md" not in INDEX.read_text(encoding="utf-8"):
    fail("policy index does not link the approved policy")

print("DOC-002 privacy and retention validation passed")
