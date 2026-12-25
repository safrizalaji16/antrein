#!/usr/bin/env python3
"""Validate SETUP-010 Next.js/Tailwind bootstrap and canonical gates."""

from __future__ import annotations

import json
import os
from pathlib import Path
import re
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
FRONTEND = ROOT / "frontend"

EXPECTED_DEPENDENCIES = {
    # ADR-0006 added jsqr and qrcode-generator, removed sharp and refreshed the versions.
    "jsqr": "1.4.0",
    "next": "16.5.3",
    "qrcode-generator": "2.0.4",
    "react": "19.2.9",
    "react-dom": "19.2.9",
}
EXPECTED_DEV_DEPENDENCIES = {
    "@eslint/js": "10.0.1",
    "@next/eslint-plugin-next": "16.5.3",
    "@playwright/test": "1.62.1",
    "@tailwindcss/postcss": "4.3.3",
    "@testing-library/dom": "10.4.1",
    "@testing-library/jest-dom": "7.0.0",
    "@testing-library/react": "16.3.2",
    "@testing-library/user-event": "14.6.1",
    "@types/node": "26.1.2",
    "@types/react": "19.2.18",
    "@types/react-dom": "19.2.4",
    "@vitejs/plugin-react": "6.0.5",
    "eslint": "10.8.0",
    "eslint-plugin-react-hooks": "7.1.1",
    "jsdom": "30.0.1",
    "postcss": "8.5.25",
    "tailwindcss": "4.3.3",
    "typescript": "6.0.3",
    "typescript-eslint": "8.65.0",
    "vite": "8.2.6",
    "vitest": "4.1.12",
}
EXPECTED_SCRIPTS = {
    "lint": "eslint . --max-warnings=0",
    "typecheck": "tsc --noEmit",
    "test": "vitest run",
    "test:watch": "vitest",
    "test:responsive": "node scripts/validate-responsive.mjs",
    "test:e2e": "playwright test",
    "build": "next build",
}
REQUIRED_ROUTES = {
    "app/(customer)/page.tsx": "Ambil antrean tanpa menunggu lama",
    "app/(staff)/staff/login/page.tsx": "Portal petugas",
    "app/(admin)/admin/operations/page.tsx": "Pantauan",
    "app/(display)/display/[locationCode]/page.tsx": "Layar antrean",
}


def fail(message: str) -> None:
    print(f"SETUP-010 validation failed: {message}", file=sys.stderr)
    raise SystemExit(1)


def read(relative: str) -> str:
    path = FRONTEND / relative
    if not path.is_file():
        fail(f"missing frontend/{relative}")
    return path.read_text()


def run(command: list[str]) -> str:
    completed = subprocess.run(
        command,
        cwd=FRONTEND,
        env=os.environ.copy(),
        text=True,
        capture_output=True,
    )
    if completed.returncode:
        detail = (completed.stdout + completed.stderr).strip()
        fail(f"{' '.join(command)} exited {completed.returncode}: {detail}")
    return completed.stdout.strip()


manifest = json.loads(read("package.json"))
if manifest.get("private") is not True or manifest.get("type") != "module":
    fail("package must be private ESM")
if manifest.get("packageManager") != "pnpm@11.18.0":
    fail("packageManager must be pnpm@11.18.0")
if manifest.get("engines", {}).get("node") != "=24.24.0":
    fail("Node engine must be exactly =24.24.0")
if manifest.get("dependencies") != EXPECTED_DEPENDENCIES:
    fail("runtime dependency matrix differs from ADR-0002/ADR-0006")
if manifest.get("devDependencies") != EXPECTED_DEV_DEPENDENCIES:
    fail("development dependency matrix differs from ADR-0002/SETUP-010")
for name, value in EXPECTED_SCRIPTS.items():
    if manifest.get("scripts", {}).get(name) != value:
        fail(f"canonical script {name} must be {value!r}")

if read(".node-version").strip() != "24.24.0":
    fail(".node-version must pin 24.24.0")
workspace = read("pnpm-workspace.yaml")
if not re.search(r"(?m)^allowBuilds: \{\}$", workspace):
    fail("pnpm allowBuilds must stay empty: no dependency runs an install script")

for relative in [
    "pnpm-lock.yaml",
    "app/layout.tsx",
    "app/globals.css",
    "src/components/app-shell.tsx",
    "src/components/app-shell.test.tsx",
    "next.config.ts",
    "postcss.config.mjs",
    "eslint.config.mjs",
    "vitest.config.ts",
    "tsconfig.json",
]:
    read(relative)
for relative, marker in REQUIRED_ROUTES.items():
    if marker not in read(relative):
        fail(f"frontend/{relative} lacks Indonesian route marker {marker!r}")

if (FRONTEND / "pages").exists():
    fail("Pages Router directory frontend/pages is forbidden")
for forbidden in ["package-lock.json", "yarn.lock", "bun.lock", "bun.lockb"]:
    if (FRONTEND / forbidden).exists() or (ROOT / forbidden).exists():
        fail(f"alternate lockfile is forbidden: {forbidden}")
layout = read("app/layout.tsx")
if 'lang="id"' not in layout or "export const viewport" not in layout:
    fail("root layout must declare Indonesian language and viewport metadata")
css = read("app/globals.css")
if '@import "tailwindcss";' not in css:
    fail("global CSS must import Tailwind CSS")
if "prefers-reduced-motion" not in css:
    fail("global CSS must respect reduced-motion preference")

if run(["node", "--version"]) != "v24.24.0":
    fail("validator must run with Node.js v24.24.0")
if run(["pnpm", "--version"]) != "11.18.0":
    fail("validator must run with pnpm 11.18.0")
for command in [
    ["pnpm", "install", "--frozen-lockfile"],
    ["pnpm", "lint"],
    ["pnpm", "typecheck"],
    ["pnpm", "test"],
    ["pnpm", "build"],
]:
    run(command)

print("SETUP-010 Next.js/Tailwind frontend validation passed")
