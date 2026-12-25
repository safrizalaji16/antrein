# ADR-0006: Security Refresh and MVP Implementation Additions

- **Status:** Proposed; implemented in the working tree and awaiting the project owner's approval
- **Date:** 2026-12-26
- **Owner:** Antrein engineering
- **Related tasks:** SEC-008, RT-002, RT-004, RT-005, CHECKIN-007, AUTH-001
- **Supersedes:** the version pins of ADR-0001 and ADR-0002 listed below; every other part of both records stays in force

## Context

ADR-0001 and ADR-0002 pinned exact versions on 2026-08-02. On 2026-12-26 `govulncheck` reported 20 reachable vulnerabilities in the Go 1.26.5 standard library, most of them in `net/http`. `pnpm audit` reported 5 critical and 9 high advisories in production packages, among them unauthenticated remote code execution in Next.js 16.2.12. Next.js published no fix on the 16.2 line, and Node.js had published several security releases on the 24 line.

ADR-0001 allows Go patch upgrades after normal validation. ADR-0002 requires a superseding record for a new Next.js or Node.js minor line. This is that record.

Building the MVP also needed four libraries and one transport detail that the earlier records do not name.

## Decision

### Versions

| Component | Before | Now | Reason |
|---|---|---|---|
| Go toolchain | 1.26.5 | 1.26.12 | Standard-library security fixes |
| Node.js | 24.18.1 | 24.24.0 | Security releases of the same LTS major |
| Next.js, `@next/eslint-plugin-next` | 16.2.12 | 16.5.3 | First line without a known advisory |
| React, React DOM | 19.2.8 | 19.2.9 | Patch |
| Vite, Vitest | 8.2.0, 4.1.10 | 8.2.6, 4.1.12 | Fixes for the development and test tools |
| `sharp` | 0.34.5 | removed | See below |

Transitive packages with an advisory moved to a fixed version inside their allowed range. `frontend/pnpm-workspace.yaml` overrides `semver` 6 for that purpose.

**No image optimizer.** The interface has no raster images. `images.unoptimized` closes the `/_next/image` endpoint, which most of the Next.js advisories concern, and `sharp` is excluded from the installation. No dependency may run an install script any more, so the `allowBuilds` list of ADR-0002 is empty. Adding raster images later needs a review of this choice.

### Added libraries

| Library | License | Use | Alternative rejected |
|---|---|---|---|
| `golang.org/x/crypto` 0.62.0 | BSD-3-Clause | Argon2id password hashes (ADR-0003) | The standard library has no memory-hard password hash |
| `gopkg.in/yaml.v3` 3.0.1 | MIT, Apache-2.0 | Tests only: every API test reply is checked against `api/openapi.yaml` | A second, hand-written copy of the contract |
| `jsqr` 1.4.0 | Apache-2.0 | Reads the location QR with the phone camera where the browser has no `BarcodeDetector` | Typing a long code by hand |
| `qrcode-generator` 2.0.4 | MIT | Draws the rotating check-in QR and the ticket link in the browser | A remote QR service, which would receive ticket links |

The fonts Atkinson Hyperlegible Next and Barlow Condensed (SIL Open Font License 1.1) are served from the repository. No page loads a third-party resource.

### Realtime transport details

ADR-0004 stays the decision. Two details were settled while building it:

1. The browser reads the event stream with `fetch` instead of `EventSource`. `EventSource` hides the HTTP status, so a client could not honor `Retry-After` on `429` and `503` or renew an expired session on `401`. The wire format, `Last-Event-ID`, heartbeat and backoff are unchanged.
2. ADR-0004 asks clients to poll while the outbox worker is late. The client cannot see that by itself: an open stream that stays silent looks healthy. The API therefore checks once per history poll whether a due event has waited longer than two seconds. While that is so, it sends `reconcile.required`, ends all streams and answers `503 REALTIME_UNAVAILABLE`. Clients read within half a second and then poll every three seconds until streams return.

A client also reads once every 30 seconds while its stream is healthy. The read is conditional and normally answers `304`. It covers values that change with time, such as an opening check-in window.

## Consequences

- Development and CI need Node.js 24.24.0 and Go 1.21 or newer, which downloads toolchain 1.26.12 by itself.
- `make audit` and a weekly CI run fail on reachable Go vulnerabilities and on high or critical package advisories, so the pins cannot age unnoticed again.
- Two moderate advisories remain in `minimatch` 10, a dependency of the lint tools. Its fix is a new major version that ESLint does not accept yet. It never processes user input here.

## Verification

`make check`, `make audit` and `make e2e`; `TestStreamsStepAsideWhileTheWorkerIsLate`; `frontend/src/lib/api/live.test.ts`.

## Follow-up

The project owner approves, changes or rejects this record. On rejection the pins return to ADR-0001 and ADR-0002, and the listed advisories need an explicit, time-bounded exception.
