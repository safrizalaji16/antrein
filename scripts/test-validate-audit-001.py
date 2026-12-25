#!/usr/bin/env python3
"""Regression tests for AUDIT-001 backlog completion validation."""

import os
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
VALIDATOR = ROOT / "scripts/validate-audit-001.py"
HEADING = "**AUDIT-001 — Define canonical audit action catalog and redaction policy**"


class AuditStatusValidationTest(unittest.TestCase):
    def run_fixture(self, body: str) -> subprocess.CompletedProcess[str]:
        with tempfile.NamedTemporaryFile("w", encoding="utf-8", delete=False) as fixture:
            fixture.write(body)
            fixture_path = fixture.name
        try:
            environment = os.environ.copy()
            environment["AUDIT001_TASK_FILE"] = fixture_path
            environment["AUDIT001_STATUS_ONLY"] = "1"
            return subprocess.run(
                ["python3", str(VALIDATOR)],
                cwd=ROOT,
                env=environment,
                text=True,
                capture_output=True,
                timeout=30,
            )
        finally:
            Path(fixture_path).unlink(missing_ok=True)

    def test_exact_completed_status_passes(self) -> None:
        result = self.run_fixture(f"- [x] {HEADING}\n  - **Status:** Completed\n")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)

    def test_incomplete_or_missing_task_fails(self) -> None:
        for body in [
            f"- [ ] {HEADING}\n  - **Status:** In Progress\n",
            f"- [ ] {HEADING}\n  - **Status:** Not Started\n",
            f"- [x] {HEADING}\n  - **Status:** Completed pending review\n",
            f"- [x] {HEADING}\n  - **Status:** Completed-but-not-final\n",
            "# no audit task\n",
        ]:
            with self.subTest(body=body):
                result = self.run_fixture(body)
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)


if __name__ == "__main__":
    unittest.main()
