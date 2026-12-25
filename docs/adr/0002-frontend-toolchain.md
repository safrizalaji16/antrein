# ADR-0002: Frontend Toolchain

- **Status:** Accepted
- **Date:** 2026-08-02
- **Decision owners:** Antrein engineering
- **Related backlog task:** ARCH-002
- **Supersedes:** None

## Context

Antrein currently has no frontend manifest, lockfile, source, lint configuration, unit/component harness, or browser test harness. `PRD.md` requires a responsive Indonesian web application whose primary journeys work from 320 CSS pixels, remain keyboard accessible, avoid color-only status communication, and receive queue updates within five seconds under normal conditions. `AGENTS.md` and `DESIGN.md` select Next.js with Tailwind CSS but leave concrete versions, routing, package ownership, and test tools unresolved.

Frontend setup must therefore establish one reproducible toolchain without mixing Next.js routing conventions or package managers. It must support customer, staff, administration, and privacy-safe public-display routes; TypeScript validation; modern-browser CSS; component interaction tests; accessibility-oriented assertions; and real browser end-to-end coverage.

## Decision

### Runtime and package manager

- Use **Node.js 24.18.1 LTS (Krypton)** for local development, CI, and container builds.
- Use **pnpm 11.18.0** as the only JavaScript package manager.
- Future `frontend/package.json` must contain `"packageManager": "pnpm@11.18.0"`, `"type": "module"`, and an exact Node engine policy compatible with Node.js 24.18.1. Future developer-version files and CI/container images must pin the same Node patch version.
- Install dependencies only from the frontend manifest and committed pnpm lockfile. npm, Yarn, and Bun lockfiles are not permitted unless a later ADR supersedes this decision.

Node.js 24 was the active LTS line and 24.18.1 was the latest published LTS patch in the official Node release index when this ADR was recorded. pnpm 11 requires Node.js 22.13 or newer, so the selected runtime satisfies the published package engine.

### Framework, UI, and language

- Use **Next.js 16.2.12** with **React 19.2.8** and **React DOM 19.2.8**.
- Use **Tailwind CSS 4.3.3**, **`@tailwindcss/postcss` 4.3.3**, and **PostCSS 8.5.25**.
- Use **TypeScript 6.0.3** with strict checking. Application JavaScript files are not introduced as an alternative implementation path; configuration files may use JavaScript only when the selected tool requires it.
- Use Next.js built-in `next/font`, metadata, image, and navigation facilities before adding overlapping framework dependencies.
- Do not select a client server-state cache, global state library, component kit, or form framework during bootstrap. Start with server-rendered data, Next/React primitives, native `fetch`, and accessible HTML controls. A later dependency needs a demonstrated product requirement and normal review.

### Linting and formatting

- Use **ESLint 10.8.0** with **`@eslint/js` 10.0.1**, **`@next/eslint-plugin-next` 16.2.12**, **`typescript-eslint` 8.65.0**, **`eslint-plugin-react-hooks` 7.1.1**, and flat configuration.
- Configure the Next.js recommended/Core Web Vitals rules, strict TypeScript-aware rules where they are stable for the project, and React Hooks rules directly from those plugins. Do not install `eslint-config-next` until its bundled React/import/accessibility plugins declare ESLint 10 compatibility; the exact-version smoke test found that its current transitive plugins accept only ESLint 9.
- Run ESLint directly; Next.js no longer supplies `next lint` as the canonical command.
- ESLint warnings fail CI through `--max-warnings=0`.
- Do not add Prettier at bootstrap. TypeScript/TSX formatting follows the repository editor conventions until a dedicated formatter decision is approved. Generated files and lockfiles are never manually reformatted.

### Unit and component tests

- Use **Vitest 4.1.10** with **Vite 8.2.0** and **`@vitejs/plugin-react` 6.0.5**. Configure the repository's `@/` alias explicitly in Vitest rather than adding a tsconfig-path loader whose current dependency metadata excludes TypeScript 6.
- Use **jsdom 30.0.1** for DOM tests.
- Use **React Testing Library 16.3.2**, **Testing Library DOM 10.4.1**, **Testing Library user-event 14.6.1**, and **Testing Library jest-dom 7.0.0**.
- Test user-observable behavior, accessible roles/names, validation, loading, empty, error, stale/offline, retry, and double-submission protection rather than component internals.
- Vitest tests do not replace browser tests for routing, hydration, browser APIs, responsive layout, service-worker/notification behavior, or realtime reconnection.

### End-to-end tests

- Use **Playwright Test 1.62.1**.
- Commit Playwright configuration and tests, not downloaded browser binaries. CI installs the browsers for the locked Playwright version with the documented Playwright install command.
- Run critical journeys on Chromium, Firefox, and WebKit. Include customer mobile projects with a 320-pixel viewport and representative desktop projects. Browser tests must not log public ticket capabilities or customer personal data.

## Approved version matrix

| Concern | Selection | Approved version |
|---|---|---:|
| JavaScript runtime | Node.js LTS | 24.18.1 |
| Package manager | pnpm | 11.18.0 |
| Web framework | Next.js | 16.2.12 |
| UI runtime | React / React DOM | 19.2.8 |
| Styling | Tailwind CSS / `@tailwindcss/postcss` | 4.3.3 |
| CSS processing | PostCSS | 8.5.25 |
| Language/type checker | TypeScript | 6.0.3 |
| Lint | ESLint | 10.8.0 |
| JavaScript lint rules | `@eslint/js` | 10.0.1 |
| Next.js lint rules | `@next/eslint-plugin-next` | 16.2.12 |
| TypeScript lint rules | `typescript-eslint` | 8.65.0 |
| React Hooks lint rules | `eslint-plugin-react-hooks` | 7.1.1 |
| Unit/component runner | Vitest | 4.1.10 |
| Unit-test transform | Vite / `@vitejs/plugin-react` | 8.2.0 / 6.0.5 |
| DOM environment | jsdom | 30.0.1 |
| Component tests | React Testing Library | 16.3.2 |
| DOM queries | Testing Library DOM | 10.4.1 |
| User interaction | Testing Library user-event | 14.6.1 |
| DOM assertions | Testing Library jest-dom | 7.0.0 |
| End-to-end tests | Playwright Test | 1.62.1 |

Future `frontend/package.json` must pin these direct versions exactly. Type packages compatible with the selected Node and React releases are pinned when SETUP-010 creates the manifest. Transitive versions are recorded by `frontend/pnpm-lock.yaml`.

## Routing and rendering convention

- Use the **Next.js App Router only** under `frontend/app`.
- Do not create `frontend/pages`, Pages Router API routes, `_app`, `_document`, or mixed-router navigation. A future migration requires its own approved plan and ADR.
- Use route groups for customer areas and explicit `/staff`, `/admin`, and `/display` segments as proposed by `DESIGN.md`.
- Use Server Components by default. Add `"use client"` only at the smallest interaction boundary that requires browser state, event handlers, or browser APIs.
- Keep queue/domain and API state in feature/lib boundaries rather than presentational components. Frontend capability checks improve usability but never replace backend authorization.
- Use Next.js route handlers only for frontend-specific boundary needs approved by architecture. The Go API remains the authoritative business API and PostgreSQL remains authoritative queue state.
- Use the framework's supported Turbopack defaults. A custom webpack pipeline requires a concrete compatibility need and review.

## Lockfile and dependency policy

- The frontend owns exactly one lockfile: **`frontend/pnpm-lock.yaml`**.
- `frontend/package.json` is the only application manifest for the initial frontend. The repository root and nested feature folders must not acquire another JavaScript lockfile.
- Commit `frontend/pnpm-workspace.yaml` as pnpm's project policy file even though the initial workspace contains one package. pnpm 11's `allowBuilds` map must explicitly allow only `sharp@0.34.5`; every newly requested dependency build script fails review/install until its package, exact version, purpose, and risk are approved in that map. `sharp` is allowed because self-hosted Next.js image optimization requires its native installation.
- Run pnpm from `frontend/`, or use `pnpm --dir frontend ...` from the repository root. CI uses a frozen lockfile and fails if the manifest and lockfile differ.
- Commit `frontend/package.json`, `frontend/pnpm-lock.yaml`, and the runtime pin together.
- Exact direct versions prevent silent manifest drift; the lockfile pins transitive dependencies and integrity hashes. Dependency updates are explicit reviewable changes that run lint, type checking, unit/component tests, browser tests as applicable, and a production build.
- A lockfile update that changes an `allowBuilds` package version must update and re-review the matching version-qualified policy entry; broad package-name or wildcard build permission is not accepted.
- Do not hand-edit the lockfile. Do not use `--no-frozen-lockfile` in CI. Do not mix pnpm major versions for the same lockfile.

## Canonical commands

After SETUP-010 creates the frontend, these are the canonical commands:

```bash
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend dev
pnpm --dir frontend lint
pnpm --dir frontend typecheck
pnpm --dir frontend test
pnpm --dir frontend test:watch
pnpm --dir frontend exec playwright install --with-deps
pnpm --dir frontend test:e2e
pnpm --dir frontend build
```

The future scripts must preserve these meanings:

```text
lint       = eslint . --max-warnings=0
typecheck  = tsc --noEmit
test       = vitest run
test:watch = vitest
test:e2e   = playwright test
build      = next build
```

`pnpm --dir frontend install --frozen-lockfile`, `lint`, `typecheck`, `test`, and `build` are required CI gates once the frontend exists. Playwright projects and their CI frequency are established by SETUP-007/SETUP-010, but critical journey changes must run the affected E2E projects before completion.

## Browser-support and test policy

Antrein supports the intersection of the selected Next.js and Tailwind CSS modern-browser baselines:

- **Chrome and Edge 111+**.
- **Firefox 128+**.
- **Safari 16.4+**.

This minimum policy is explicit rather than relying on developer-local browsers. It matches Tailwind CSS v4's required browser features while remaining within Next.js's published modern-browser support. Unsupported older browsers receive no guarantee; the application must still fail safely without exposing data or corrupting queue mutations.

Validation policy:

- Playwright runs current locked Chromium, Firefox, and WebKit engines in CI.
- Critical customer flows are checked at 320 CSS pixels and representative mobile/desktop viewports.
- Before pilot/release, primary journeys receive manual smoke coverage on real supported Safari/iOS Safari and a current Chrome/Edge device, because Playwright WebKit is not a complete substitute for every shipped Safari/device combination.
- Accessibility validation includes keyboard operation, semantic labels/roles, focus handling, no color-only status, reduced-motion behavior where applicable, and automated checks added by later quality tasks.
- Browser support is reviewed when Next.js or Tailwind changes its minimums. Broadening support below this baseline requires a separate compatibility decision and evidence.

## Compatibility constraints

- Next.js 16.2.12 declares Node.js `>=20.9.0`; Node.js 24.18.1 satisfies it.
- pnpm 11.18.0 declares Node.js `>=22.13`; Node.js 24.18.1 satisfies it.
- ESLint 10.8.0 supports Node.js `^20.19.0`, `^22.13.0`, or `>=24`; Node.js 24.18.1 satisfies it. `typescript-eslint` 8.65.0 accepts ESLint 10 and TypeScript versions below 6.1, so TypeScript 6.0.3 satisfies its peer range. `eslint-plugin-react-hooks` 7.1.1 accepts ESLint 10. `@next/eslint-plugin-next` 16.2.12 has no ESLint peer restriction.
- Vitest 4.1.10 accepts Node.js 20, 22, or 24+ and Vite 6, 7, or 8. Vite 8.2.0 and its React plugin support Node.js 24.
- jsdom 30.0.1 requires Node.js 24.15.0 or newer on the selected major; Node.js 24.18.1 satisfies it.
- Playwright Test 1.62.1 requires Node.js 20 or newer.
- Tailwind CSS v4 depends on modern CSS features. Do not silently transpile it for browsers below the approved baseline.
- React Server Components and Next.js server/client boundaries must not expose secrets or public ticket capabilities through logs, analytics, static output, or shared caches.

## Rejected alternatives

- **Pages Router or a mixed App/Pages Router:** rejected because the repository is new and `DESIGN.md` already proposes the App Router. Mixing conventions adds duplicate data-fetching, routing, and layout models.
- **npm, Yarn, or Bun:** viable package managers, but rejected to preserve one fast deterministic install path and one lockfile. Their lockfiles are prohibited alongside pnpm's.
- **Node.js Current instead of LTS:** rejected for the application baseline because LTS gives a longer, more predictable CI/container support window.
- **JavaScript without strict TypeScript:** rejected because shared API contracts, role/capability rendering, queue states, and realtime reconciliation benefit from compile-time validation.
- **TypeScript 7 at bootstrap:** supported experimentally by Next.js, but rejected for this matrix because the current `typescript-eslint` release supports TypeScript only below 6.1. TypeScript 6.0.3 is the newest version that gives a peer-clean lint toolchain.
- **`eslint-config-next` with ESLint 10:** deferred because its bundled `eslint-plugin-react`, `eslint-plugin-jsx-a11y`, and `eslint-plugin-import` releases currently declare only ESLint 9 compatibility. Direct compatible Next.js, TypeScript, and Hooks plugins avoid an expiring ESLint 9 baseline without suppressing peer failures.
- **Jest as the initial unit runner:** viable, but rejected because Vitest supplies a modern Vite-compatible TypeScript/React loop with the required jsdom and coverage ecosystem.
- **Cypress as the initial E2E runner:** viable, but rejected because Playwright provides one runner for Chromium, Firefox, and WebKit with multiple viewport projects.
- **Tailwind CSS v3 for legacy browsers:** rejected because no product requirement supports browsers below the selected modern baseline.
- **A global state library, server-state cache, form framework, or UI kit at bootstrap:** rejected until real feature complexity demonstrates the need. Their absence does not authorize ad hoc business logic in components.
- **Prettier at bootstrap:** deferred rather than prohibited permanently; formatting must not create another unresolved tool choice inside ARCH-002.

## Consequences

### Positive

- Frontend setup has pinned runtime, framework, styling, language, lint, unit/component, and browser-test versions.
- One App Router convention and one lockfile remove bootstrap ambiguity.
- The browser policy aligns with both Next.js and Tailwind CSS v4.
- Component tests and real browser tests have distinct responsibilities.
- Exact direct versions and frozen installs make dependency changes reviewable.

### Trade-offs

- The modern-browser baseline excludes older Safari, Firefox, Chrome, and Edge versions.
- App Router and Server Components require deliberate server/client boundaries and hydration testing.
- pnpm must be installed at the pinned version on developer and CI machines.
- pnpm 11 intentionally blocks unreviewed dependency install scripts, so dependency updates can require an explicit build-script allow/deny review before a frozen install succeeds.
- Playwright's browser downloads increase CI setup time and storage.
- Not selecting state/form/component libraries means early features must demonstrate a need before adding them.

## Verification sources

Version availability and compatibility were checked on 2026-08-02 against official release documentation and package metadata:

- Node.js release policy and releases: <https://nodejs.org/en/about/previous-releases> and <https://nodejs.org/dist/index.json>
- pnpm installation and Node compatibility: <https://pnpm.io/installation>
- pnpm 11 build-script policy: <https://pnpm.io/blog/releases/11.0>
- Next.js 16.2 release: <https://nextjs.org/blog/next-16-2>
- Next.js App Router installation, defaults, Node requirement, and supported browsers: <https://nextjs.org/docs/app/getting-started/installation>
- Next.js self-hosted image optimization dependency: <https://nextjs.org/docs/messages/install-sharp>
- Next.js browser architecture: <https://nextjs.org/docs/architecture/supported-browsers>
- Tailwind CSS compatibility: <https://tailwindcss.com/docs/compatibility>
- TypeScript 6.0 release notes: <https://www.typescriptlang.org/docs/handbook/release-notes/typescript-6-0.html>
- ESLint 10 release/Node support: <https://eslint.org/blog/2026/02/eslint-v10.0.0-released/>
- Vitest requirements: <https://vitest.dev/guide/>
- Testing Library user-event guidance: <https://testing-library.com/docs/user-event/intro/>
- Playwright installation/system requirements: <https://playwright.dev/docs/intro>
- Package release and engine/peer metadata: <https://registry.npmjs.org/> for every exact package in the approved matrix.

An isolated compatibility smoke project must install the exact matrix with Node.js 24.18.1 and pnpm 11.18.0, then pass ESLint, TypeScript, Vitest/React Testing Library, and a Next.js production build before ARCH-002 is complete.

## Follow-up

- SETUP-001 creates the approved repository boundaries.
- SETUP-010 creates `frontend/package.json`, `frontend/pnpm-lock.yaml`, App Router source, Tailwind/PostCSS configuration, strict TypeScript configuration, and the canonical scripts.
- SETUP-007 establishes shared unit/component and Playwright harnesses and CI execution.
- ARCH-003 decides browser authentication/session topology before protected workflows.
- ARCH-004 decides realtime transport and polling/SSE integration details.
- Any change to the package manager, router convention, Node major/minor line, Next.js major/minor line, or browser minimums must supersede this ADR. Normal patch dependency updates remain explicit reviewed manifest/lockfile changes with the full applicable validation suite.
