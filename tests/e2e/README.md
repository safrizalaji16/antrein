# End-to-End Tests

Playwright journeys in Google Chrome against the deployed API, frontend and PostgreSQL, through the same HTTPS proxy as a user.

```bash
make up seed
make e2e
cd frontend && pnpm test:e2e supervisor   # one file
cd frontend && pnpm test:e2e --project=speed --no-deps
```

The tests read `SEED_PASSWORD` from `deploy/.env`. `E2E_BASE_URL` and `E2E_ADMIN_PASSWORD` point them at another local stack.

| File | Journey |
|---|---|
| `journey.spec.ts` | Booking to completion with three live screens, cancellation, duplicates, offline, walk-in |
| `supervisor.spec.ts` | Skip, restore, reassignment, extension, cancellation with reason |
| `admin.spec.ts` | New service until it can be booked, closing a day, users, CSV and audit |
| `display.spec.ts` | No customer data, voice only after activation, two officers at once |
| `session.spec.ts` | Sign-in, refused pages, refresh across tabs, sign-out everywhere |
| `alerts.spec.ts` | Browser notification after permission, without number or name; ticket works when refused |
| `camera.spec.ts` | Camera reads the location QR on the ticket page |
| `layout.spec.ts` | 320 px, names of controls, headings, contrast (WCAG AA), security headers |
| `speed.spec.ts` | Customer pages within three seconds on a slow phone |

## Rules

- Each test creates its own location, service and staff through the API. Tests never share a queue and may run in parallel and repeatedly.
- Tests do not write to the database. Past dates and closing times belong to the backend integration tests, which control the clock.
- No fixed waits. An assertion waits for what the user would see, at most five seconds where the PRD demands it.
- A browser error or a blocked script fails the test.
- `speed.spec.ts` runs alone after all others. Page timings mean nothing while four browsers share the processor.
- Requests that a test sends itself use `steady` from `support.ts`, which repeats connection resets. Its comment explains the cause.
- Traces stay on the machine, because they contain ticket links.
