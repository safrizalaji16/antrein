#!/usr/bin/env python3
"""Validate SETUP-009 Go API/worker bootstrap: pins, thin entry points, lifecycle."""

from pathlib import Path
import os
import re
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
BACKEND = ROOT / "backend"


def fail(message: str) -> None:
    raise SystemExit(f"SETUP-009 validation failed: {message}")


def run(command: list[str], *, cwd: Path = BACKEND, timeout: int = 300) -> subprocess.CompletedProcess[str]:
    environment = os.environ.copy()
    environment["GOTOOLCHAIN"] = "auto"
    result = subprocess.run(
        command,
        cwd=cwd,
        env=environment,
        text=True,
        capture_output=True,
        timeout=timeout,
    )
    if result.returncode != 0:
        detail = (result.stdout + result.stderr).strip()
        fail(f"command failed ({' '.join(command)}): {detail}")
    return result


go_mod_path = BACKEND / "go.mod"
if not go_mod_path.is_file():
    fail("missing backend/go.mod")
go_mod = go_mod_path.read_text(encoding="utf-8")
required_module_lines = [
    "module github.com/safrizalaji16/antrein/backend",
    "go 1.26.0",
    "toolchain go1.26.12",
    "github.com/golang-migrate/migrate/v4 v4.19.1",
    "github.com/google/uuid v1.6.0",
    "github.com/jackc/pgx/v5 v5.10.0",
    "github.com/testcontainers/testcontainers-go v0.43.0",
    # Added by ADR-0006.
    "golang.org/x/crypto v0.62.0",
    "gopkg.in/yaml.v3 v3.0.1",
]
for line in required_module_lines:
    if line not in go_mod:
        fail(f"backend/go.mod is missing approved pin: {line}")

entrypoints = {
    "api": BACKEND / "cmd/api/main.go",
    "worker": BACKEND / "cmd/worker/main.go",
}
for name, path in entrypoints.items():
    if not path.is_file():
        fail(f"missing backend/cmd/{name}/main.go")
    source = path.read_text(encoding="utf-8")
    required_source = [
        '"github.com/safrizalaji16/antrein/backend/internal/platform/bootstrap"',
        '"github.com/safrizalaji16/antrein/backend/internal/platform/process"',
        f'process.Main("{name}"',
        "bootstrap.Open(",
    ]
    for marker in required_source:
        if marker not in source:
            fail(f"backend/cmd/{name}/main.go is missing lifecycle wiring: {marker}")

process_source = BACKEND / "internal/platform/process/process.go"
process_test = BACKEND / "internal/platform/process/process_test.go"
for marker in ["signal.NotifyContext", "syscall.SIGINT", "syscall.SIGTERM"]:
    if process_source.is_file() and marker not in process_source.read_text(encoding="utf-8"):
        fail(f"internal/platform/process does not handle graceful shutdown: {marker}")
if not process_source.is_file() or not process_test.is_file():
    fail("missing tested internal/platform/process lifecycle package")

version = run(["go", "env", "GOVERSION"]).stdout.strip()
if version != "go1.26.12":
    fail(f"selected Go toolchain is {version}, want go1.26.12")

run(["go", "test", "./internal/platform/process/..."])

with tempfile.TemporaryDirectory(prefix="antrein-setup009-") as temp:
    output_directory = Path(temp)
    binaries: dict[str, Path] = {}
    for name in entrypoints:
        binary = output_directory / name
        run(["go", "build", "-o", str(binary), f"./cmd/{name}"])
        binaries[name] = binary

    # Without configuration a process must refuse to start, name what is missing,
    # and never print a value. A full start needs PostgreSQL and is covered by
    # backend/test/integration.
    for name, binary in binaries.items():
        result = subprocess.run([str(binary)], cwd=BACKEND, env={}, text=True, capture_output=True, timeout=10)
        if result.returncode != 1 or "DATABASE_URL is required" not in result.stderr:
            fail(f"{name} accepted missing configuration: exit {result.returncode}: {result.stderr.strip()}")

boundary = run(["python3", "scripts/validate-repository-boundaries.py"], cwd=ROOT)
if "repository boundary validation passed" not in boundary.stdout:
    fail("repository boundary validator did not report success")

# The entry points stay thin: wiring belongs to internal/platform/bootstrap.
for name, path in entrypoints.items():
    source = path.read_text(encoding="utf-8")
    for forbidden in ["net/http", "pgx", "database/sql"]:
        if forbidden in source:
            fail(f"backend/cmd/{name}/main.go contains wiring that belongs to platform/bootstrap: {forbidden}")

print("SETUP-009 Go API/worker bootstrap validation passed")
