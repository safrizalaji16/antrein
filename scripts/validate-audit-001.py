#!/usr/bin/env python3
"""Validate AUDIT-001 canonical catalog and deny-by-default redaction policy."""

from pathlib import Path
import os
import re
import subprocess

ROOT = Path(__file__).resolve().parents[1]
BACKEND = ROOT / "backend"
AUDIT = BACKEND / "internal/audit/domain"
TASK_FILE = Path(os.environ.get("AUDIT001_TASK_FILE", ROOT / "TASK.md"))


def fail(message: str) -> None:
    raise SystemExit(f"AUDIT-001 validation failed: {message}")


def run(command: list[str], *, cwd: Path = BACKEND) -> subprocess.CompletedProcess[str]:
    environment = os.environ.copy()
    environment["GOTOOLCHAIN"] = "auto"
    result = subprocess.run(
        command,
        cwd=cwd,
        env=environment,
        text=True,
        capture_output=True,
        timeout=300,
    )
    if result.returncode != 0:
        fail(f"command failed ({' '.join(command)}): {(result.stdout + result.stderr).strip()}")
    return result


def require_completed_audit_task(backlog: str) -> None:
    block = re.search(
        r"^- \[x\] \*\*AUDIT-001 — Define canonical audit action catalog and redaction policy\*\*\n(?P<body>(?:  .*\n?)*)",
        backlog,
        re.MULTILINE,
    )
    if block is None:
        fail("TASK.md must mark AUDIT-001 checked and Status: Completed")
        return
    statuses = re.findall(r"^  - \*\*Status:\*\* ([^\r\n]+)$", block.group("body"), re.MULTILINE)
    if statuses != ["Completed"]:
        fail("TASK.md must mark AUDIT-001 checked and Status: Completed")


if os.environ.get("AUDIT001_STATUS_ONLY") == "1":
    require_completed_audit_task(TASK_FILE.read_text(encoding="utf-8"))
    print("AUDIT-001 backlog completion validation passed")
    raise SystemExit(0)


required_files = [
    AUDIT / "catalog.go",
    AUDIT / "catalog_test.go",
    AUDIT / "redact.go",
    AUDIT / "redact_test.go",
    ROOT / "docs/architecture/audit-catalog.md",
    ROOT / "scripts/test-validate-audit-001.py",
]
for path in required_files:
    if not path.is_file():
        fail(f"missing {path.relative_to(ROOT)}")

catalog_source = (AUDIT / "catalog.go").read_text(encoding="utf-8")
redact_source = (AUDIT / "redact.go").read_text(encoding="utf-8")
catalog_tests = (AUDIT / "catalog_test.go").read_text(encoding="utf-8")
redact_tests = (AUDIT / "redact_test.go").read_text(encoding="utf-8")
documentation = (ROOT / "docs/architecture/audit-catalog.md").read_text(encoding="utf-8")
status_tests = (ROOT / "scripts/test-validate-audit-001.py").read_text(encoding="utf-8")

required_actions = [
    "auth.login_succeeded",
    "auth.login_failed",
    "auth.session_revoked",
    "queue.check_in_assisted",
    "queue.cancelled",
    "queue.called",
    "queue.recalled",
    "queue.skipped",
    "queue.restored",
    "queue.no_show",
    "queue.reassigned",
    "queue.priority_changed",
    "queue.manually_reordered",
    "queue.status_overridden",
    "queue.registered",
    "queue.checked_in",
    "queue.serving_started",
    "queue.completed",
    "queue.expired",
    "counter_session.opened",
    "counter_session.closed",
    "report.exported",
    "outbox.redriven",
    "organization.updated",
    "location.updated",
    "location.status_changed",
    "service.updated",
    "service.status_changed",
    "capacity.updated",
    "schedule.updated",
    "holiday.updated",
    "check_in_policy.updated",
    "lateness_policy.updated",
    "counter.updated",
    "counter_service.updated",
    "user.created",
    "user.status_changed",
    "user.location_changed",
    "role.changed",
    "permission.changed",
]
for action in required_actions:
    if f'"{action}"' not in catalog_source:
        fail(f"catalog source is missing action {action}")
    if f"`{action}`" not in documentation:
        fail(f"coverage map is missing action {action}")

required_contract_markers = [
    "ActorAnonymous",
    "ActorCustomer",
    "ActorUser",
    "ActorSystem",
    "ErrActorIDForbidden",
    "ErrSystemActorForbidden",
    "ErrPolicyVersionForbidden",
    "ErrPolicyVersionRequired",
    "RequireEntityID",
    "RequireRequestID",
    "RequireLocationID",
    "RequireReason",
    "NetworkContextRelevant",
    "type ReasonCode string",
    "func AllowedReasonCodes(",
    "var reasonCodes = map[Action]map[ActorType][]ReasonCode",
    "ErrActorIDInvalid",
    "ErrEntityIDInvalid",
    "ErrRequestIDInvalid",
    "ErrLocationIDInvalid",
    "func ValidateContext(",
    "func Catalog(",
]
for marker in required_contract_markers:
    if marker not in catalog_source:
        fail(f"catalog contract is missing {marker}")

required_redaction_markers = [
    "func Redact(",
    "func AllowedFields(",
    "fieldPolicies",
    "sensitiveKeyFragments",
    "enumString",
    "uuidV7",
    "boundedInteger",
    "utcTimestamp",
    "calendarDate",
    "clockTime",
    "ianaTimezone",
    "sort.Strings(fields)",
]
for marker in required_redaction_markers:
    if marker not in redact_source:
        fail(f"redaction contract is missing {marker}")

allowlist_section = redact_source.split("var sensitiveKeyFragments", maxsplit=1)[0]
for forbidden in [
    '"phone"',
    '"customer_name"',
    '"password"',
    '"credential"',
    '"token"',
    '"proof"',
    '"internal_note"',
    '"additional_fields"',
    '"failure_code"',
    '"report_type"',
    '"event_type"',
    '"last_error_code"',
    '"name"',
    '"code"',
]:
    if forbidden in allowlist_section:
        fail(f"sensitive field appears in allowlist: {forbidden}")

for marker in [
    "deny-by-default",
    "system jobs",
    "policy version",
    "PRD §13.2",
    "AGENTS §14",
    "DESIGN §30",
    "OpenAPI",
    "does not authorize arbitrary status assignment",
    "unsupported transition",
    "generic secret",
]:
    if marker.lower() not in documentation.lower():
        fail(f"audit documentation is missing marker: {marker}")

for marker, source in [
    ("TestValidateContextEnforcesExclusiveActorAttribution", catalog_tests),
    ("TestValidateContextRejectsUnregisteredOrPIIBearingReasonCodes", catalog_tests),
    ("TestCanonicalReasonCodesCoverEveryRequiredActorAndAreDefensiveCopies", catalog_tests),
    ("TestEveryAllowedFieldRejectsRepresentativePIIAndSecrets", redact_tests),
    ("TestRedactRejectsUnsafeValuesInAllowedFields", redact_tests),
]:
    if marker not in source:
        fail(f"required regression test is missing: {marker}")

for marker in ["Completed pending review", "Completed-but-not-final"]:
    if marker not in status_tests:
        fail(f"completion-status negative fixture is missing: {marker}")

if "ActionQueueStatusOverridden:  define(EntityQueueTicket, true, true, ActorUser)" not in catalog_source:
    fail("queue.status_overridden must be location-scoped, reason-required, and user-attributed")

run(["go", "test", "./internal/audit/domain"])
run(["go", "test", "-race", "./internal/audit/domain"])
run(["go", "vet", "./internal/audit/domain"])

require_completed_audit_task(TASK_FILE.read_text(encoding="utf-8"))

print("AUDIT-001 canonical audit catalog and redaction validation passed")
