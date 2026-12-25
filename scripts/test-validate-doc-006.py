#!/usr/bin/env python3
"""Adversarial regression tests for the DOC-006 validator."""

from __future__ import annotations

import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path
from typing import Callable


ROOT = Path(__file__).resolve().parents[1]
VALIDATOR = ROOT / "scripts/validate-doc-006.py"
REQUIRED = (
    "PRD.md",
    "AGENTS.md",
    "DESIGN.md",
    "TASK.md",
    "README.md",
    "docs/architecture/open-questions-register.md",
    "docs/adr/README.md",
    "docs/adr/0001-go-backend-toolchain.md",
    "docs/adr/0002-frontend-toolchain.md",
    "docs/adr/0003-browser-authentication-session-topology.md",
    "docs/adr/0004-sse-realtime-and-redis-scope.md",
    "docs/adr/0005-free-local-development-and-deferred-production.md",
    "docs/product-decisions/queue-policies.md",
    "docs/product-decisions/channels.md",
    "docs/policies/data-retention.md",
    "scripts/validate-adr-0001.py",
    "scripts/validate-adr-0002.py",
    "scripts/validate-adr-0003.py",
    "scripts/validate-adr-0004.py",
    "scripts/validate-adr-0005.py",
    "scripts/validate-doc-001.py",
    "scripts/validate-doc-002.py",
    "scripts/validate-doc-003.py",
    "backend/go.mod",
    "frontend/package.json",
)


class ValidatorTests(unittest.TestCase):
    def fixture(self) -> Path:
        temporary = Path(self.enterContext(tempfile.TemporaryDirectory()))
        for relative in REQUIRED:
            source = ROOT / relative
            target = temporary / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(source, target)

        task = temporary / "TASK.md"
        text = task.read_text(encoding="utf-8").replace(
            "- [ ] **DOC-006 — Record approved architecture and policy decisions**",
            "- [x] **DOC-006 — Record approved architecture and policy decisions**",
            1,
        )
        start = text.index("- [x] **DOC-006")
        end = text.index("\n- [", start)  # the next task, open or completed
        block = text[start:end].replace("- **Status:** In Progress", "- **Status:** Completed", 1)
        task.write_text(text[:start] + block + text[end:], encoding="utf-8")
        return temporary

    def run_validator(self, root: Path) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            ["python3", str(VALIDATOR), "--root", str(root)],
            check=False,
            capture_output=True,
            text=True,
        )

    def assert_rejected(self, root: Path, marker: str) -> None:
        result = self.run_validator(root)
        self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn(marker, result.stdout + result.stderr)

    def assert_rejected_any(self, root: Path) -> None:
        result = self.run_validator(root)
        self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)

    def mutate_register_row(
        self, root: Path, question_id: str, mutation: Callable[[list[str]], None]
    ) -> None:
        path = root / "docs/architecture/open-questions-register.md"
        lines = path.read_text(encoding="utf-8").splitlines()
        found = False
        for index, line in enumerate(lines):
            if line.startswith(f"| {question_id} |"):
                cells = [cell.strip() for cell in line.strip("|").split("|")]
                mutation(cells)
                lines[index] = "| " + " | ".join(cells) + " |"
                found = True
                break
        self.assertTrue(found, question_id)
        path.write_text("\n".join(lines) + "\n", encoding="utf-8")

    def test_completed_fixture_passes(self) -> None:
        result = self.run_validator(self.fixture())
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("traceability validation passed", result.stdout)

    def test_near_match_completion_status_is_rejected(self) -> None:
        root = self.fixture()
        task = root / "TASK.md"
        text = task.read_text(encoding="utf-8")
        start = text.index("- [x] **DOC-006")
        end = text.index("\n- [", start)  # the next task, open or completed
        block = text[start:end].replace(
            "- **Status:** Completed", "- **Status:** Completed pending review", 1
        )
        task.write_text(text[:start] + block + text[end:], encoding="utf-8")
        self.assert_rejected(root, "status must be exactly Completed")

    def test_missing_open_question_is_rejected(self) -> None:
        root = self.fixture()
        register = root / "docs/architecture/open-questions-register.md"
        lines = register.read_text(encoding="utf-8").splitlines()
        register.write_text(
            "\n".join(line for line in lines if not line.startswith("| DESIGN-E-10 |")) + "\n",
            encoding="utf-8",
        )
        self.assert_rejected(root, "open-question identity/order mismatch")

    def test_wrong_source_question_mapping_is_rejected(self) -> None:
        root = self.fixture()
        self.mutate_register_row(root, "PRD-OQ-01", lambda cells: cells.__setitem__(1, "Expected operational volume"))
        self.assert_rejected(root, "maps the wrong source question")

    def test_production_deferral_cannot_masquerade_as_approved(self) -> None:
        root = self.fixture()
        def settle(cells: list[str]) -> None:
            cells[2] = "Approved"
            cells[5] = "No"
        self.mutate_register_row(root, "DESIGN-E-07", settle)
        self.assert_rejected(root, "disposition must be Deferred")

    def test_fabricated_production_evidence_is_rejected(self) -> None:
        root = self.fixture()
        self.mutate_register_row(
            root,
            "DESIGN-E-07",
            lambda cells: cells.__setitem__(4, "production deployment verified at `deploy/production.yaml`"),
        )
        self.assert_rejected(root, "evidence is missing")

    def test_wrong_governing_decision_on_row_is_rejected(self) -> None:
        root = self.fixture()
        self.mutate_register_row(
            root,
            "PRD-OQ-01",
            lambda cells: cells.__setitem__(3, cells[3].replace("queue-policies.md", "channels.md")),
        )
        self.assert_rejected(root, "decision trace is missing")

    def test_unlinked_governing_decision_markers_are_rejected(self) -> None:
        root = self.fixture()
        self.mutate_register_row(
            root,
            "PRD-OQ-01",
            lambda cells: cells.__setitem__(
                3, "General-service MVP in QUEUE_POLICY_V1 (queue-policies.md)"
            ),
        )
        self.assert_rejected(root, "must use Markdown links")

    def test_row_order_is_canonical(self) -> None:
        root = self.fixture()
        register = root / "docs/architecture/open-questions-register.md"
        lines = register.read_text(encoding="utf-8").splitlines()
        first = next(i for i, line in enumerate(lines) if line.startswith("| PRD-OQ-01 |"))
        second = next(i for i, line in enumerate(lines) if line.startswith("| PRD-OQ-02 |"))
        lines[first], lines[second] = lines[second], lines[first]
        register.write_text("\n".join(lines) + "\n", encoding="utf-8")
        self.assert_rejected(root, "identity/order mismatch")

    def test_each_decision_index_metadata_class_is_required(self) -> None:
        for field_index, field_name in (
            (1, "status"),
            (2, "owner"),
            (3, "date"),
            (4, "supersedes"),
            (5, "evidence"),
        ):
            with self.subTest(field=field_name):
                root = self.fixture()
                index = root / "docs/adr/README.md"
                lines = index.read_text(encoding="utf-8").splitlines()
                for number, line in enumerate(lines):
                    if line.startswith("| [ADR-0001]"):
                        cells = [cell.strip() for cell in line.strip("|").split("|")]
                        cells[field_index] = ""
                        lines[number] = "| " + " | ".join(cells) + " |"
                        break
                index.write_text("\n".join(lines) + "\n", encoding="utf-8")
                self.assert_rejected(root, "index metadata must not be blank")

    def test_nonexistent_backticked_evidence_path_is_rejected(self) -> None:
        root = self.fixture()
        self.mutate_register_row(
            root,
            "DESIGN-E-07",
            lambda cells: cells.__setitem__(
                4, cells[4] + "; production artifact `deploy/production.yaml`"
            ),
        )
        self.assert_rejected(root, "evidence path does not exist")

    def test_nonexistent_bare_evidence_filename_is_rejected(self) -> None:
        root = self.fixture()
        self.mutate_register_row(
            root,
            "DESIGN-E-07",
            lambda cells: cells.__setitem__(4, cells[4] + "; artifact `does-not-exist.md`"),
        )
        self.assert_rejected(root, "evidence path does not exist")

    def test_each_decision_source_status_is_canonical(self) -> None:
        cases = (
            ("docs/adr/0001-go-backend-toolchain.md", "- **Status:** Accepted"),
            ("docs/adr/0002-frontend-toolchain.md", "- **Status:** Accepted"),
            ("docs/adr/0003-browser-authentication-session-topology.md", "- **Status:** Accepted"),
            ("docs/adr/0004-sse-realtime-and-redis-scope.md", "- **Status:** Accepted"),
            (
                "docs/adr/0005-free-local-development-and-deferred-production.md",
                "- **Status:** Accepted for non-production development only",
            ),
            ("docs/product-decisions/queue-policies.md", "- **Status:** Approved"),
            ("docs/policies/data-retention.md", "- **Status:** Approved"),
            ("docs/product-decisions/channels.md", "- **Status:** Approved"),
        )
        for relative, canonical in cases:
            with self.subTest(source=relative):
                root = self.fixture()
                source = root / relative
                source.write_text(
                    source.read_text(encoding="utf-8").replace(canonical, "- **Status:** Draft", 1),
                    encoding="utf-8",
                )
                self.assert_rejected(root, "canonical source status must be exactly")

    def test_adr_and_policy_status_spoofing_is_rejected(self) -> None:
        cases = (
            ("docs/adr/0001-go-backend-toolchain.md", "- **Status:** Accepted"),
            ("docs/product-decisions/queue-policies.md", "- **Status:** Approved"),
        )
        for relative, canonical in cases:
            with self.subTest(source=relative):
                root = self.fixture()
                source = root / relative
                source.write_text(
                    source.read_text(encoding="utf-8").replace(
                        canonical,
                        "- **Status:** Draft\n\nHistorical text only: " + canonical.removeprefix("- "),
                        1,
                    ),
                    encoding="utf-8",
                )
                self.assert_rejected(root, "canonical source status must be exactly")

    def test_each_release_boundary_row_is_required(self) -> None:
        boundaries = (
            "Production provider/topology (`ARCH-005`)",
            "Operational volume (`PRD-OQ-11`, `DESIGN-E-08`)",
            "Branch/deployment inventory (`PRD-OQ-02`)",
            "Dead-letter operations (`DESIGN-E-10`)",
            "External messaging (`NOTIFY-010`)",
        )
        for boundary in boundaries:
            with self.subTest(boundary=boundary):
                root = self.fixture()
                register = root / "docs/architecture/open-questions-register.md"
                lines = register.read_text(encoding="utf-8").splitlines()
                register.write_text(
                    "\n".join(line for line in lines if not line.startswith(f"| {boundary} |")) + "\n",
                    encoding="utf-8",
                )
                self.assert_rejected(root, "release-boundary table must contain exactly five")

    def test_approved_question_cannot_be_changed_to_deferred(self) -> None:
        root = self.fixture()
        self.mutate_register_row(
            root, "PRD-OQ-01", lambda cells: cells.__setitem__(2, "Deferred")
        )
        self.assert_rejected(root, "disposition must be Approved")

    def test_prd_agents_conflict_boundary_is_required(self) -> None:
        root = self.fixture()
        register = root / "docs/architecture/open-questions-register.md"
        register.write_text(
            register.read_text(encoding="utf-8").replace(
                "No decision record may override `PRD.md` or `AGENTS.md`",
                "Decision records may override source documents",
                1,
            ),
            encoding="utf-8",
        )
        self.assert_rejected(root, "conflict/defer boundary")

    def test_missing_decision_target_is_rejected(self) -> None:
        root = self.fixture()
        (root / "docs/adr/0004-sse-realtime-and-redis-scope.md").unlink()
        self.assert_rejected(root, "decision target is missing")

    def test_cycle_three_independent_bypass_matrix_is_rejected(self) -> None:
        def replace(root: Path, relative: str, old: str, new: str) -> None:
            path = root / relative
            text = path.read_text(encoding="utf-8")
            self.assertIn(old, text)
            path.write_text(text.replace(old, new, 1), encoding="utf-8")

        def wrong_title(root: Path) -> None:
            replace(
                root,
                "TASK.md",
                "DOC-006 — Record approved architecture and policy decisions",
                "DOC-006 — Unrelated completed work",
            )

        def wrong_link_directory(root: Path) -> None:
            replace(root, "docs/architecture/open-questions-register.md", "../product-decisions/queue-policies.md", "../wrong/queue-policies.md")

        def hidden_decision(root: Path) -> None:
            self.mutate_register_row(root, "PRD-OQ-01", lambda c: c.__setitem__(3, "Unrelated visible decision <!-- General-service MVP in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) -->"))

        def hidden_evidence(root: Path) -> None:
            self.mutate_register_row(root, "PRD-OQ-01", lambda c: c.__setitem__(4, "Unrelated visible evidence <!-- `docs/product-decisions/queue-policies.md`; `scripts/validate-doc-001.py` -->"))

        def stale_status(root: Path) -> None:
            path = "docs/adr/0001-go-backend-toolchain.md"
            replace(root, path, "- **Status:** Accepted", "- **State:** Draft")
            source = root / path
            source.write_text(source.read_text(encoding="utf-8") + "\nHistorical: - **Status:** Accepted\n", encoding="utf-8")

        def plain_missing_path(root: Path) -> None:
            self.mutate_register_row(root, "DESIGN-E-07", lambda c: c.__setitem__(4, c[4] + "; missing/path.yaml"))

        def anchored_missing_path(root: Path) -> None:
            self.mutate_register_row(root, "DESIGN-E-07", lambda c: c.__setitem__(4, c[4] + "; `does-not-exist.md#proof`"))

        def arbitrary_owner(root: Path) -> None:
            replace(root, "docs/adr/README.md", "| Accepted | Antrein engineering |", "| Accepted | Arbitrary owner |")

        def arbitrary_supersedes(root: Path) -> None:
            replace(root, "docs/adr/README.md", "| 2026-08-02 | None |", "| 2026-08-02 | Arbitrary predecessor |")

        def unlinked_index_source(root: Path) -> None:
            replace(root, "docs/adr/README.md", "[ADR-0001](0001-go-backend-toolchain.md)", "ADR-0001 0001-go-backend-toolchain.md")

        def wrong_index_path(root: Path) -> None:
            replace(root, "docs/adr/README.md", "[ADR-0001](0001-go-backend-toolchain.md)", "[ADR-0001](wrong/0001-go-backend-toolchain.md)")

        def hidden_index_evidence(root: Path) -> None:
            replace(root, "docs/adr/README.md", "`backend/go.mod`, process lifecycle tests, `scripts/validate-adr-0001.py`", "unrelated <!-- `backend/go.mod`, process lifecycle tests, `scripts/validate-adr-0001.py` -->")

        def reordered_index(root: Path) -> None:
            path = root / "docs/adr/README.md"; lines = path.read_text(encoding="utf-8").splitlines(); lines[6], lines[7] = lines[7], lines[6]; path.write_text("\n".join(lines) + "\n", encoding="utf-8")

        def relocated_boundary(root: Path) -> None:
            path = root / "docs/architecture/open-questions-register.md"; lines = path.read_text(encoding="utf-8").splitlines(); row = next(line for line in lines if line.startswith("| Production provider/topology")); lines.remove(row); lines.append(row); path.write_text("\n".join(lines) + "\n", encoding="utf-8")

        def sixth_boundary(root: Path) -> None:
            replace(root, "docs/architecture/open-questions-register.md", "| External messaging (`NOTIFY-010`) | Explicitly excluded", "| Extra boundary | Deferred | Prohibited |\n| External messaging (`NOTIFY-010`) | Explicitly excluded")

        def comment_only_conflict(root: Path) -> None:
            rule = "If an ADR/policy conflicts with `PRD.md` or `AGENTS.md`, the implementation remains blocked until the authoritative source or decision is explicitly reconciled."
            replace(root, "docs/architecture/open-questions-register.md", rule, "Decision records may override authoritative sources. <!-- " + rule + " -->")

        def reordered_prd_questions(root: Path) -> None:
            path = root / "PRD.md"; text = path.read_text(encoding="utf-8"); first = "Which industry will Antrein serve"; second = "Will the organization operate one location or multiple branches"; text = text.replace(first, "__SWAP__", 1).replace(second, first, 1).replace("__SWAP__", second, 1); path.write_text(text, encoding="utf-8")

        def stale_commented_prd_question(root: Path) -> None:
            marker = "Which industry will Antrein serve"
            replace(root, "PRD.md", marker, "Which unrelated industry question applies <!-- " + marker + " -->")

        cases = (
            wrong_title, wrong_link_directory, hidden_decision, hidden_evidence,
            stale_status, plain_missing_path, anchored_missing_path, arbitrary_owner,
            arbitrary_supersedes, unlinked_index_source, wrong_index_path,
            hidden_index_evidence, reordered_index, relocated_boundary, sixth_boundary,
            comment_only_conflict, reordered_prd_questions, stale_commented_prd_question,
        )
        for mutation in cases:
            with self.subTest(mutation=mutation.__name__):
                root = self.fixture()
                mutation(root)
                self.assert_rejected_any(root)


if __name__ == "__main__":
    unittest.main()
