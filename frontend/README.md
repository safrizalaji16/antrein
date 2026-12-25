# Frontend

Next.js App Router and Tailwind CSS for customers, staff, administration and public displays. `SETUP-010` created the project; the interface language is Indonesian.

## Layout

```text
app/                     routes and layouts only
src/features/<feature>/  screens and their state: booking, check-in, ticket, display, staff, admin, legal
src/components/          presentation only
src/lib/api/             typed client, idempotency, live resources (REST with event-stream hints)
src/lib/auth/            session state, refresh, return path
```

A feature never imports the inside of another feature. The browser calls the Go API on the same origin; Next.js holds no session and proxies nothing. Permissions in the interface come from the API and are a convenience, never the protection.

## Commands

Use Node.js 24.24.0 (`.node-version`) and pnpm 11.18.0.

```bash
pnpm install --frozen-lockfile
pnpm lint
pnpm typecheck
pnpm test
pnpm build
pnpm test:e2e          # needs the running, seeded stack; see tests/e2e
pnpm test:responsive   # quick 320 px check of the main pages
```

`make dev` in the repository root starts Next.js together with the API. Next.js alone shows only the error states.

## Conventions

- Mutations go through `useAction` in `src/lib/api`. It keeps one idempotency key per intent, so a retry cannot book or call twice.
- A page whose first content needs data calls `requestEarly` in its server component, so the request starts before the scripts have loaded. Never use it for ticket links.
- Data that changes goes through `useLive`. It reads over REST, treats stream events as hints, and falls back to polling.
- Every screen handles loading, empty, error, offline and old data. Status is never shown by color alone.
- `proxy.ts` sets a nonce-based Content Security Policy. Inline styles and scripts are blocked in production; use classes.
- Install scripts of packages are blocked, and images are served as they are (see [ADR-0006](../docs/adr/0006-security-refresh-and-mvp-additions.md)).
