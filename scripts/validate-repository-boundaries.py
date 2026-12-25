#!/usr/bin/env python3
"""Validate SETUP-001 repository boundaries and dependency direction."""

from pathlib import Path
import argparse
import re

ROOT = Path(__file__).resolve().parents[1]
BOUNDARY_DOC = ROOT / "docs/architecture/repository-boundaries.md"

parser = argparse.ArgumentParser()
parser.add_argument(
    "--setup-only",
    action="store_true",
    help="also prove SETUP-001 did not prematurely bootstrap application code",
)
args = parser.parse_args()


def fail(message: str) -> None:
    raise SystemExit(f"SETUP-001 validation failed: {message}")


required_directories = [
    "backend",
    "frontend",
    "api",
    "tests/e2e",
    "deploy",
    "docs/architecture",
]
for relative in required_directories:
    path = ROOT / relative
    if not path.exists():
        fail(f"missing directory: {relative}")
    if not path.is_dir() or path.is_symlink():
        fail(f"boundary must be a real directory, not a file/symlink: {relative}")

required_files = [
    "backend/README.md",
    "frontend/README.md",
    "api/README.md",
    "tests/e2e/README.md",
    "deploy/README.md",
    "docs/architecture/repository-boundaries.md",
]
for relative in required_files:
    if not (ROOT / relative).is_file():
        fail(f"missing ownership document: {relative}")

premature_bootstrap_files = [
    "backend/go.mod",
    "backend/go.sum",
    "backend/cmd/api/main.go",
    "backend/cmd/worker/main.go",
    "frontend/package.json",
    "frontend/pnpm-lock.yaml",
    "frontend/next.config.ts",
    "frontend/next.config.js",
    "api/openapi.yaml",
    "compose.yaml",
    "docker-compose.yml",
]
if args.setup_only:
    for relative in premature_bootstrap_files:
        if (ROOT / relative).exists():
            fail(f"bootstrap/feature artifact belongs to a later task: {relative}")

text = BOUNDARY_DOC.read_text(encoding="utf-8")
sections = [
    "## Physical repository boundaries",
    "## Backend modules and layer ownership",
    "## Backend dependency direction",
    "## Cross-module communication",
    "## Frontend ownership and dependency direction",
    "## API, end-to-end, deployment, and documentation ownership",
    "## Bootstrap deferrals",
    "## Automated boundary check",
]
for section in sections:
    if section not in text:
        fail(f"missing boundary section: {section}")

required_phrases = [
    "HTTP/SSE transport -> application service -> domain",
    "repository interfaces",
    "PostgreSQL/provider adapters",
    "dependencies point inward",
    "domain",
    "application (`app`)",
    "repository",
    "transport",
    "worker",
    "frontend feature",
    "business rules remain in `domain`/`app`",
    "explicit application interfaces",
    "durable domain events",
    "no direct table mutation",
    "shared UI remains presentation-only",
    "backend/cmd/api",
    "backend/cmd/worker",
    "backend/internal/<module>",
    "backend/migrations",
    "backend/test/integration",
    "backend/test/concurrency",
    "frontend/app",
    "frontend/src/features",
    "frontend/src/components",
    "frontend/src/lib/api",
    "frontend/src/lib/auth",
    "frontend/src/styles",
    "frontend/public",
    "frontend/tests",
    "api/openapi.yaml",
    "tests/e2e",
    "deploy",
    "SETUP-009",
    "SETUP-010",
    "SETUP-004",
    "SETUP-005",
    "python3 scripts/validate-repository-boundaries.py",
]
for phrase in required_phrases:
    if phrase.lower() not in text.lower():
        fail(f"missing boundary rule: {phrase}")

modules = [
    "auth",
    "users",
    "locations",
    "services",
    "schedules",
    "counters",
    "queues",
    "notifications",
    "reports",
    "audit",
    "realtime",
    "platform",
]
for module in modules:
    if not re.search(rf"\|\s*`?{re.escape(module)}`?\s*\|", text):
        fail(f"module ownership table is missing: {module}")

layers = ["domain", "app", "repository", "transport", "worker", "frontend feature"]
for layer in layers:
    if not re.search(rf"\|\s*`?{re.escape(layer)}`?\s*\|", text, flags=re.IGNORECASE):
        fail(f"layer ownership table is missing: {layer}")

root_readme = (ROOT / "README.md").read_text(encoding="utf-8")
if "docs/architecture/repository-boundaries.md" not in root_readme:
    fail("root README does not link repository boundary documentation")

boundary_readmes = {
    "backend/README.md": ["SETUP-009", "domain", "app", "repository", "transport", "worker"],
    "frontend/README.md": ["SETUP-010", "App Router", "feature"],
    "api/README.md": ["SETUP-004", "OpenAPI"],
    "tests/e2e/README.md": ["end-to-end", "deployed API", "frontend", "PostgreSQL"],
    "deploy/README.md": ["ARCH-005", "non-production", "SETUP-005"],
}
for relative, phrases in boundary_readmes.items():
    content = (ROOT / relative).read_text(encoding="utf-8")
    for phrase in phrases:
        if phrase.lower() not in content.lower():
            fail(f"{relative} is missing ownership/deferral text: {phrase}")

# Future-proof the boundary check: reject known inward-dependency violations if Go
# files appear later. Imports are inspected conservatively by repository path.
layer_forbidden = {
    "domain": ("/app", "/repository", "/transport", "/worker", "/platform"),
    "app": ("/repository", "/transport", "/worker"),
    "repository": ("/transport", "/worker"),
    "transport": ("/repository", "/worker"),
    "worker": ("/transport", "/repository"),
}
backend_internal = ROOT / "backend/internal"
if backend_internal.exists():
    for source in backend_internal.rglob("*.go"):
        relative = source.relative_to(backend_internal)
        parts = list(relative.parts)
        if len(parts) < 3:
            fail(f"Go source is outside <module>/<layer> boundary: backend/internal/{relative}")
        module, layer = parts[0], parts[1]
        if layer not in layer_forbidden and module != "platform":
            fail(f"unknown backend layer for boundary enforcement: backend/internal/{relative}")
        content = source.read_text(encoding="utf-8")
        for forbidden in layer_forbidden.get(layer, ()):
            if re.search(rf'"[^"\n]*/internal/[^/"\n]+{re.escape(forbidden)}(?:/[^"\n]*)?"', content):
                fail(f"forbidden inward dependency in {source.relative_to(ROOT)}: {layer} -> {forbidden[1:]}")

# No feature/source code belongs to SETUP-001 itself. Later bootstrap tasks run
# the normal boundary checks without this one-time assertion.
if args.setup_only:
    code_suffixes = {".go", ".ts", ".tsx", ".js", ".jsx", ".sql"}
    for boundary in ["backend", "frontend", "api", "tests/e2e", "deploy"]:
        for path in (ROOT / boundary).rglob("*"):
            if path.is_file() and path.suffix.lower() in code_suffixes:
                fail(f"SETUP-001 must not add feature/bootstrap code: {path.relative_to(ROOT)}")

print("SETUP-001 repository boundary validation passed")
