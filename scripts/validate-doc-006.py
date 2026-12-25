#!/usr/bin/env python3
"""Fail-closed validation for DOC-006 decision traceability."""

from __future__ import annotations

import argparse
import hashlib
import re
from dataclasses import dataclass
from pathlib import Path
from typing import NoReturn


CANONICAL_HASHES = {
    "PRD.md": "612af4f351e9aac09d46c1d4d118bcff923eb88eb29e95bb05060a7e9d06a3de",
    "AGENTS.md": "ce01a91767e256e6d7c6bb768f50964a02f1fe13d595ea6851553776be84e23b",
    "DESIGN.md": "b72c7f319849c571fcf9a9d69776f9ed5fe53b1b22bd0b199abd85ef96f038a4",
    "docs/architecture/open-questions-register.md": "e9b8b626c492ac6ad222f63a8dea5ad8bfa642a190077d7234717d5dfda68410",
    "docs/adr/README.md": "e183cb532ca00ff3e96bca96948c5184865e72765efd2262765e1f6220e8c44d",
    "README.md": "dbd5e3e6f8622384427fa7db89cc228e63de81988fb8cbc6f98175a71d85eea3",
    "docs/adr/0001-go-backend-toolchain.md": "8aaf3a6cb9ee3730474eb35eaed8430d1718db2264e655b7e27cde95312e0cfe",
    "docs/adr/0002-frontend-toolchain.md": "0c99753611a16ad1c070ebcd33b5a3bb6c05ef09c2d9937a7d4e89bd11e124fd",
    "docs/adr/0003-browser-authentication-session-topology.md": "76a9a14fbc624a2c3e65daa9773e7de9d55ac46d89aa405f31c123c9df3551f0",
    "docs/adr/0004-sse-realtime-and-redis-scope.md": "745c1f3d2c63e8d2c9ada52fef8a4144e39a5e9776b03b49d69694d8ad69ae6f",
    "docs/adr/0005-free-local-development-and-deferred-production.md": "4c9723efeabf304a4d168f24f1050cb5845cfb46515169645c35849c58504dd1",
    "docs/product-decisions/queue-policies.md": "8b6748d9e1bb79194cf83deb66df54e43964b58e0756b2913c3feaea0078c5df",
    "docs/policies/data-retention.md": "6a4c6bfe29c13b595827a9a7e6f158e1207e96d5dee1fe567faa6aac187f7250",
    "docs/product-decisions/channels.md": "9f56fd3beb81b7ca3069461f383a3e76e4cc4885d20fc0e221d370a41ae50b01",
}


DECISION_TARGETS = {
    "ADR-0001": ("docs/adr/0001-go-backend-toolchain.md", "Accepted", "scripts/validate-adr-0001.py"),
    "ADR-0002": ("docs/adr/0002-frontend-toolchain.md", "Accepted", "scripts/validate-adr-0002.py"),
    "ADR-0003": ("docs/adr/0003-browser-authentication-session-topology.md", "Accepted", "scripts/validate-adr-0003.py"),
    "ADR-0004": ("docs/adr/0004-sse-realtime-and-redis-scope.md", "Accepted", "scripts/validate-adr-0004.py"),
    "ADR-0005": ("docs/adr/0005-free-local-development-and-deferred-production.md", "Accepted for non-production development only", "scripts/validate-adr-0005.py --interim"),
    "QUEUE_POLICY_V1": ("docs/product-decisions/queue-policies.md", "Approved", "scripts/validate-doc-001.py"),
    "PRIVACY_POLICY_V1": ("docs/policies/data-retention.md", "Approved", "scripts/validate-doc-002.py"),
    "CHANNEL_POLICY_V1": ("docs/product-decisions/channels.md", "Approved", "scripts/validate-doc-003.py"),
}
INDEX_STATUSES = {
    "ADR-0001": "Accepted",
    "ADR-0002": "Accepted",
    "ADR-0003": "Accepted",
    "ADR-0004": "Accepted",
    "ADR-0005": "Accepted for non-production development only",
    "QUEUE_POLICY_V1": "Approved",
    "PRIVACY_POLICY_V1": "Approved baseline with production entries still required",
    "CHANNEL_POLICY_V1": "Approved",
}
SOURCE_MARKERS = {
    "PRD.md": (
        "Which industry will Antrein serve",
        "Will the organization operate one location or multiple branches",
        "Must customers sign in or verify an OTP",
        "Are tickets limited to the current day",
        "What are the lateness rules",
        "Is on-site check-in mandatory",
        "Are priority categories required",
        "Do online and walk-in tickets share capacity",
        "Which notification channels are mandatory at launch",
        "Are printed tickets and physical displays or speakers required",
        "What are the expected daily volume",
        "How long must customer data be retained",
    ),
    "DESIGN.md": (
        "Exact check-in mechanism",
        "Check-in opening time, deadline, late-arrival handling",
        "Priority categories, evidence, verifier",
        "Booking horizon and same-day cutoff",
        "Whether online and walk-in share only sequence",
        "Whether customer OTP recovery is required",
        "Notification thresholds and whether any external channel",
        "Customer, audit, report, and backup retention periods",
        "Public-display voice announcement requirement",
        "Whether sensitive service-specific fields or document uploads",
        "Go HTTP router/framework, SQL access approach",
        "Next.js App Router approval and server-state/form libraries",
        "Final approval of SSE recommendation versus WebSocket",
        "Session cookie topology, exact access/refresh TTLs",
        "Whether Redis is needed at initial launch",
        "Notification/browser-push implementation",
        "Deployment/cloud provider, managed PostgreSQL",
        "Peak requests per second, branch/service/counter counts",
        "Single-organization deployment confirmation",
        "Exact outbox retention, idempotency retention",
    ),
}


@dataclass(frozen=True)
class ExpectedRow:
    question_id: str
    question: str
    disposition: str
    decision_markers: tuple[str, ...]
    evidence_markers: tuple[str, ...]
    blocker: str  # "No" or "Required"


def row(question_id: str, question: str, disposition: str, decision: str, evidence: str, blocker: str = "No") -> ExpectedRow:
    return ExpectedRow(question_id, question, disposition, tuple(decision.split("|")), tuple(evidence.split("|")), blocker)


EXPECTED_ROWS = (
    row("PRD-OQ-01", "Launch industry", "Approved", "queue-policies.md|QUEUE_POLICY_V1", "docs/product-decisions/queue-policies.md|scripts/validate-doc-001.py"),
    row("PRD-OQ-02", "One location or multiple branches", "Unresolved", "0001-go-backend-toolchain.md|ARCH-005|PERF-005", "TASK.md", "Required"),
    row("PRD-OQ-03", "Customer sign-in or OTP", "Approved", "channels.md|data-retention.md", "PUBLIC-*|no provider credential or SDK exists"),
    row("PRD-OQ-04", "Same-day or advance booking", "Approved", "queue-policies.md", "scripts/validate-doc-001.py"),
    row("PRD-OQ-05", "Lateness and recalls", "Approved", "queue-policies.md", "scripts/validate-doc-001.py|audit reason catalog"),
    row("PRD-OQ-06", "On-site check-in mechanism", "Approved", "queue-policies.md", "CHANNEL_POLICY_V1|CHECKIN-*"),
    row("PRD-OQ-07", "Priority categories", "Approved", "queue-policies.md", "Policy validator|reject non-default priority"),
    row("PRD-OQ-08", "Online/walk-in capacity", "Approved", "queue-policies.md", "database/queue concurrency tests"),
    row("PRD-OQ-09", "Mandatory notification channels", "Approved", "channels.md", "scripts/validate-doc-003.py|NOTIFY-010|Blocked"),
    row("PRD-OQ-10", "Printed tickets, displays, speakers", "Approved", "channels.md", "Channel validator|display/voice tests"),
    row("PRD-OQ-11", "Expected operational volume", "Unresolved", "PERF-005|ARCH-005", "TASK.md", "Required"),
    row("PRD-OQ-12", "Customer-data retention", "Approved", "data-retention.md", "scripts/validate-doc-002.py"),
    row("DESIGN-P-01", "Exact check-in mechanism", "Approved", "queue-policies.md", "Queue policy validator|CHANNEL_POLICY_V1"),
    row("DESIGN-P-02", "Check-in timing, late arrival, recalls, no-show/expired", "Approved", "queue-policies.md", "Policy validator|canonical audit reasons"),
    row("DESIGN-P-03", "Priority eligibility and ordering", "Approved", "queue-policies.md", "call-next tests"),
    row("DESIGN-P-04", "Booking horizon and cutoff", "Approved", "queue-policies.md", "availability tests"),
    row("DESIGN-P-05", "Online/walk-in sequence and quota", "Approved", "queue-policies.md", "final-capacity concurrency tests"),
    row("DESIGN-P-06", "OTP recovery/provider", "Approved", "channels.md", "NOTIFY-010|Blocked|provider/SDK absent"),
    row("DESIGN-P-07", "Notification thresholds/external channels", "Approved", "channels.md", "notification dedupe tests"),
    row("DESIGN-P-08", "Retention periods", "Approved", "data-retention.md", "Privacy validator|retention jobs"),
    row("DESIGN-P-09", "Public-display voice", "Approved", "channels.md", "accessibility/device UAT"),
    row("DESIGN-P-10", "Sensitive fields/uploads", "Approved", "data-retention.md", "Privacy validator|no upload field/storage exists"),
    row("DESIGN-E-01", "Go HTTP/SQL/migration/validation/logging/UUID stack", "Approved", "0001-go-backend-toolchain.md", "backend/go.mod|scripts/validate-adr-0001.py"),
    row("DESIGN-E-02", "Next App Router and frontend libraries", "Approved", "0002-frontend-toolchain.md", "frontend/package.json|lockfile|scripts/validate-adr-0002.py"),
    row("DESIGN-E-03", "SSE versus WebSocket", "Approved", "0004-sse-realtime-and-redis-scope.md", "scripts/validate-adr-0004.py"),
    row("DESIGN-E-04", "Session topology and TTLs", "Approved", "0003-browser-authentication-session-topology.md", "scripts/validate-adr-0003.py"),
    row("DESIGN-E-05", "Redis launch need", "Approved", "0004-sse-realtime-and-redis-scope.md", "ADR validator|no Redis dependency currently exists"),
    row("DESIGN-E-06", "Notifications/browser push/external providers", "Approved", "channels.md", "Channel validator|NOTIFY-010|Blocked"),
    row("DESIGN-E-07", "Cloud, PostgreSQL, backup, observability providers", "Deferred", "0005-free-local-development-and-deferred-production.md|ARCH-005|Blocked", "scripts/validate-adr-0005.py --interim|no deployment configuration exists", "Required"),
    row("DESIGN-E-08", "Peak load and concurrency targets", "Unresolved", "PRD floors|not an approved production load profile", "PERF-005|ARCH-005|TASK.md", "Required"),
    row("DESIGN-E-09", "Single-organization launch scope", "Approved", "0001-go-backend-toolchain.md", "organization IDs"),
    row("DESIGN-E-10", "Outbox/idempotency/dead-letter retention and operation", "Deferred", "data-retention.md|dead-letter ownership/replay procedure waits", "NOTIFY-001|OBS-*|TASK.md", "Required"),
)


def fail(message: str) -> NoReturn:
    raise SystemExit(f"DOC-006 validation failed: {message}")


def visible_markdown(text: str) -> str:
    return re.sub(r"<!--.*?-->", "", text, flags=re.DOTALL)


def validate_canonical_hashes(root: Path) -> None:
    for relative, expected in CANONICAL_HASHES.items():
        target = root / relative
        if not target.is_file():
            fail(f"canonical file is missing: {relative}")
        actual = hashlib.sha256(target.read_bytes()).hexdigest()
        if actual != expected:
            fail(f"canonical document drift: {relative}")


def task_block(task_text: str) -> str:
    match = re.search(
        r"^- \[(?P<checked>[ x])\] \*\*DOC-006 — Record approved architecture and policy decisions\*\*\n"
        r"(?P<body>.*?)(?=^- \[[ x]\] \*\*DOC-007 —|\Z)",
        task_text,
        re.MULTILINE | re.DOTALL,
    )
    if not match:
        fail("missing exact canonical DOC-006 task heading/block")
    if match.group("checked") != "x":
        fail("DOC-006 must have an exact checked task heading")
    block = match.group(0)
    statuses = re.findall(r"^\s+- \*\*Status:\*\* (.+)$", block, re.MULTILINE)
    if statuses != ["Completed"]:
        fail(f"DOC-006 status must be exactly Completed; found {statuses!r}")
    return block


def parse_table_rows(text: str, id_pattern: str, columns: int) -> list[list[str]]:
    rows: list[list[str]] = []
    for line in text.splitlines():
        if not line.startswith("|") or line.startswith("|---"):
            continue
        cells = [cell.strip() for cell in line.strip("|").split("|")]
        if cells and re.fullmatch(id_pattern, cells[0]):
            if len(cells) != columns:
                fail(f"row {cells[0]} must contain exactly {columns} columns")
            rows.append(cells)
    return rows


def validate_register(root: Path, register: str) -> None:
    for section in (
        "## Disposition contract",
        "## PRD open-question trace",
        "## DESIGN product/operational trace",
        "## DESIGN engineering/provider trace",
        "## Release blockers and explicit deferrals",
        "## Change and supersession rules",
    ):
        if section not in register:
            fail(f"open-question register is missing section: {section}")

    rows = parse_table_rows(register, r"(?:PRD-OQ|DESIGN-[PE])-\d{2}", 7)
    ids = [cells[0] for cells in rows]
    expected_ids = [expected.question_id for expected in EXPECTED_ROWS]
    if ids != expected_ids:
        fail(f"open-question identity/order mismatch; found={ids}, expected={expected_ids}")

    for cells, expected in zip(rows, EXPECTED_ROWS, strict=True):
        question_id, question, disposition, decision, evidence, blocker, owner = cells
        if question != expected.question:
            fail(f"{question_id} maps the wrong source question: {question!r}")
        if disposition != expected.disposition:
            fail(f"{question_id} disposition must be {expected.disposition}; found {disposition}")
        for marker in expected.decision_markers:
            if marker not in decision:
                fail(f"{question_id} decision trace is missing {marker!r}")
        linked_basenames = {
            Path(target.split("#", 1)[0]).name
            for target in re.findall(r"\[[^\]]+\]\(([^)]+)\)", decision)
            if "://" not in target
        }
        required_links = {marker for marker in expected.decision_markers if marker.endswith(".md")}
        if not required_links.issubset(linked_basenames):
            fail(
                f"{question_id} governing decision must use Markdown links; "
                f"missing={sorted(required_links - linked_basenames)}"
            )
        for basename in required_links:
            expected_paths = [
                root / relative
                for relative, _, _ in DECISION_TARGETS.values()
                if Path(relative).name == basename
            ]
            matching_targets = []
            for target_text in re.findall(r"\[[^\]]+\]\(([^)]+)\)", decision):
                clean_target = target_text.split("#", 1)[0].split("?", 1)[0]
                if Path(clean_target).name == basename:
                    matching_targets.append(
                        ((root / "docs/architecture") / clean_target).resolve()
                    )
            if len(expected_paths) != 1 or matching_targets != [expected_paths[0].resolve()]:
                fail(f"{question_id} governing link does not resolve to {basename}")
        for marker in expected.evidence_markers:
            if marker not in evidence:
                fail(f"{question_id} evidence is missing {marker!r}")
        if expected.blocker == "No" and blocker != "No":
            fail(f"{question_id} is settled but has blocker {blocker!r}")
        if expected.blocker == "Required" and blocker == "No":
            fail(f"{question_id} requires an explicit release blocker")
        if not owner or owner == "—":
            fail(f"{question_id} has no decision/resolution owner")

        for candidate in re.findall(r"`([^`]+)`", evidence):
            path_text = (
                candidate.split(" ", 1)[0]
                .split("#", 1)[0]
                .split("?", 1)[0]
                .rstrip(";,.")
            )
            pathlike = "/" in path_text or Path(path_text).suffix in {
                ".md", ".py", ".json", ".yaml", ".yml", ".toml", ".mod"
            }
            if pathlike and "*" not in path_text and not (root / path_text).exists():
                fail(f"{question_id} evidence path does not exist: {path_text}")

    prohibited = (
        "production deployment verified",
        "production provider approved",
        "production readiness passed",
        "ARCH-005 is Completed",
        "external messaging provider approved",
    )
    for phrase in prohibited:
        if phrase.casefold() in register.casefold():
            fail(f"register contains unsupported claim: {phrase}")

    boundary_markers = (
        "Production provider selection remains deferred",
        "No decision record may override `PRD.md` or `AGENTS.md`",
    )
    for marker in boundary_markers:
        if marker not in register:
            fail(f"register is missing required conflict/defer boundary: {marker}")

    release_section = register.split("## Release blockers and explicit deferrals", 1)[1].split(
        "\n## ", 1
    )[0]
    release_data_lines = [
        line
        for line in release_section.splitlines()
        if line.startswith("|") and not line.startswith("|---") and not line.startswith("| Boundary |")
    ]
    if len(release_data_lines) != 5:
        fail(f"release-boundary table must contain exactly five data rows; found {len(release_data_lines)}")
    boundary_rows = parse_table_rows(
        release_section,
        r"(?:Production provider/topology \(`ARCH-005`\)|Operational volume \(`PRD-OQ-11`, `DESIGN-E-08`\)|Branch/deployment inventory \(`PRD-OQ-02`\)|Dead-letter operations \(`DESIGN-E-10`\)|External messaging \(`NOTIFY-010`\))",
        3,
    )
    expected_boundaries = (
        ("Production provider/topology (`ARCH-005`)", "Blocked; ADR-0005 is local-only", "Public staging/production"),
        ("Operational volume (`PRD-OQ-11`, `DESIGN-E-08`)", "Unresolved", "Production sizing"),
        ("Branch/deployment inventory (`PRD-OQ-02`)", "Unresolved", "final branch topology"),
        ("Dead-letter operations (`DESIGN-E-10`)", "Deferred", "named replay authority"),
        ("External messaging (`NOTIFY-010`)", "task Blocked", "Vendor SDKs"),
    )
    if [cells[0] for cells in boundary_rows] != [expected[0] for expected in expected_boundaries]:
        fail("release-boundary table coverage/order mismatch")
    for cells, expected in zip(boundary_rows, expected_boundaries, strict=True):
        for column, marker in zip(cells, expected, strict=True):
            if marker not in column:
                fail(f"release-boundary row {cells[0]} is missing {marker!r}")

    change_section = register.split("## Change and supersession rules", 1)[1]
    conflict_rule = (
        "If an ADR/policy conflicts with `PRD.md` or `AGENTS.md`, the implementation remains "
        "blocked until the authoritative source or decision is explicitly reconciled."
    )
    if conflict_rule not in change_section:
        fail("change/supersession section lacks the exact PRD/AGENTS conflict rule")


def validate_index(root: Path, index: str) -> None:
    header = "| Decision | Status | Owner | Date | Supersedes | Implementation/evidence |"
    if header not in index:
        fail("ADR index lacks status/owner/date/supersession/evidence columns")

    data_rows: dict[str, list[str]] = {}
    row_order: list[str] = []
    for line in index.splitlines():
        if not line.startswith("|") or line.startswith("|---") or line.startswith("| Decision |"):
            continue
        cells = [cell.strip() for cell in line.strip("|").split("|")]
        keys = [key for key in DECISION_TARGETS if key in cells[0]] if cells else []
        if not keys:
            continue
        if len(keys) != 1 or len(cells) != 6:
            fail(f"invalid decision index row: {line}")
        key = keys[0]
        if key in data_rows:
            fail(f"duplicate decision index row: {key}")
        data_rows[key] = cells
        row_order.append(key)

    if set(data_rows) != set(DECISION_TARGETS):
        fail(f"decision index coverage mismatch: {sorted(data_rows)}")
    if row_order != list(DECISION_TARGETS):
        fail(f"decision index order mismatch: {row_order}")

    for key, (relative_path, status_marker, evidence_marker) in DECISION_TARGETS.items():
        target = root / relative_path
        if not target.is_file():
            fail(f"decision target is missing: {relative_path}")
        target_text = visible_markdown(target.read_text(encoding="utf-8"))
        metadata_prefix = "\n".join(target_text.splitlines()[:12])
        source_statuses = re.findall(r"^- \*\*Status:\*\* (.+)$", metadata_prefix, re.MULTILINE)
        if source_statuses != [status_marker]:
            fail(
                f"{key} canonical source status must be exactly {status_marker!r}; "
                f"found {source_statuses!r}"
            )

        decision, status, owner, date, supersedes, evidence = data_rows[key]
        if any(not value or value == "—" for value in (decision, status, owner, date, supersedes, evidence)):
            fail(f"{key} index metadata must not be blank")
        if status != INDEX_STATUSES[key]:
            fail(f"{key} index status must be {INDEX_STATUSES[key]!r}; found {status!r}")
        if date != "2026-08-02":
            fail(f"{key} index date must be 2026-08-02; found {date!r}")
        links = re.findall(r"\[[^\]]+\]\(([^)]+)\)", decision)
        resolved_links = {
            ((root / "docs/adr") / link.split("#", 1)[0].split("?", 1)[0]).resolve()
            for link in links
            if "://" not in link
        }
        if target.resolve() not in resolved_links:
            fail(f"{key} index row does not link its exact governing source")
        if evidence_marker not in evidence:
            fail(f"{key} index evidence is missing {evidence_marker!r}")


def validate(root: Path) -> None:
    register_path = root / "docs/architecture/open-questions-register.md"
    index_path = root / "docs/adr/README.md"
    readme_path = root / "README.md"
    task_path = root / "TASK.md"
    required = (register_path, index_path, readme_path, task_path, *(root / name for name in SOURCE_MARKERS))
    for path in required:
        if not path.is_file():
            fail(f"missing {path.relative_to(root)}")

    task = task_path.read_text(encoding="utf-8")
    body = task_block(task)
    statuses = re.findall(r"^\s+- \*\*Status:\*\* (.+)$", body, re.MULTILINE)
    if statuses != ["Completed"]:
        fail(f"DOC-006 status must be exactly Completed; found {statuses!r}")

    for source_name, markers in SOURCE_MARKERS.items():
        source = visible_markdown((root / source_name).read_text(encoding="utf-8"))
        missing = [marker for marker in markers if marker not in source]
        if missing:
            fail(f"{source_name} open-question source changed; missing markers={missing}")

    register = visible_markdown(register_path.read_text(encoding="utf-8"))
    index = visible_markdown(index_path.read_text(encoding="utf-8"))
    readme = visible_markdown(readme_path.read_text(encoding="utf-8"))
    validate_register(root, register)
    validate_index(root, index)

    if "docs/architecture/open-questions-register.md" not in readme:
        fail("root README does not link the Open Questions Register")
    validate_canonical_hashes(root)
    print("DOC-006 architecture and policy decision traceability validation passed")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    args = parser.parse_args()
    validate(args.root.resolve())


if __name__ == "__main__":
    main()
