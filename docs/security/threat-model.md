# Threat Model and Data Inventory

Scope: the MVP as built, on the local topology of ADR-0005. A production release needs a new review of the hosting, network and key-management parts, and an independent test (SEC-009).

## Assets and where they live

| Data | Stored as | Visible to | Removed |
|---|---|---|---|
| Name, phone, custom answers, internal note | AES-256-GCM ciphertext | Staff of the location see a shortened name and the last four digits | At most 90 days after the ticket ends |
| Phone for duplicates and search | HMAC-SHA-256 digest | Nobody | With the ticket |
| Ticket link | HMAC-SHA-256 digest | Whoever holds the link | Works until 7 days after the ticket ends |
| Staff password | Argon2id hash | Nobody | 90 days after deactivation |
| Session | HMAC-SHA-256 digest of both tokens | Nobody | 7 days after its absolute expiry |
| Audit record | Codes and internal IDs, no customer data | Supervisor and administrators within their scope | 24 months; address and user agent 90 days |
| Metrics and logs | Route templates, codes, counts | Operators | Set by the host |

## Trust boundaries

1. Browser to Caddy: HTTPS only, one origin, no CORS.
2. Caddy to API and Next.js: private network. The API accepts a forwarded address only from `TRUSTED_PROXY_CIDRS`.
3. API and worker to PostgreSQL: separate roles without DDL.
4. Operator to `antreinctl`: schema owner credentials, never inside a serving container.

## Threats and controls

| Threat | Control | Evidence |
|---|---|---|
| Guessing ticket links | 256 random bits; unknown, expired and rotated links give the same answer; misses are limited per address | `access_test.go`, `journey_test.go` |
| Leaking ticket links | `no-referrer`, `no-store`, no third-party resource, no proxy access log, route templates in application logs, camera and QR handled in the browser | `layout.spec.ts`, `httpserver_test.go` |
| Remote check-in with a photo of the QR | The QR is signed and valid for at most five minutes. A photo sent within that time still works; staff see arrivals and may cancel with a reason | `journey_test.go`, `camera.spec.ts` |
| Filling the capacity with false bookings | Limits of 5 bookings per phone in 10 minutes and 60 per address per minute, one active ticket per phone, service and date. Phone numbers are not verified, so a patient attacker with many addresses can still take places | Residual risk; OTP needs NOTIFY-010 |
| Password guessing | 5 attempts per account and 30 per address per minute, the same answer and work for unknown accounts | `access_test.go` |
| Stolen session cookie | `HttpOnly`, `Secure`, `SameSite`; 15-minute access token; refresh rotation; reuse of an old token ends the whole session | `access_test.go`, `session.spec.ts` |
| Cross-site request | Exact `Origin`, `Sec-Fetch-Site` and a session-bound CSRF token on every mutation | `httpserver_test.go`, `access_test.go` |
| Script injection | React escaping, nonce-based CSP without `unsafe-inline`, no HTML from users | `layout.spec.ts`; the test browser fails on any CSP error |
| SQL injection | Parameters only; no SQL text is built from input | Code review |
| CSV formula injection | Cells that start with a formula character are neutralized | `reports/app` tests |
| Acting outside role or location | Permission and location check in every use case; foreign resources answer `404` | `access_test.go`, `admin_test.go` |
| Privilege escalation through user administration | Nobody can grant a role or location beyond their own scope; changes end the target's sessions | `admin_test.go` |
| Changing history | Append-only grants on audit records and queue events | `lifecycle_test.go`, restore drill |
| Personal data on public displays | The display type holds only numbers, counters and times | `display.spec.ts`, contract check |
| Personal data in alerts | Generic text without number or service | `voice.test.ts`, `notifications` tests |
| Vulnerable dependency | Exact pins, lockfiles, no install scripts, `make audit` weekly in CI | [ADR-0006](../adr/0006-security-refresh-and-mvp-additions.md) |
| Loss of keys | Not solved. The keys are environment variables without rotation. `PRIVACY_POLICY_V1` requires a managed key service | Blocks production (ARCH-005) |

## Open before production

- Managed keys with versions and rotation, managed secrets, network policy and a web application firewall: ARCH-005.
- The support-case process for full personal data and the verified data-subject workflow.
- Independent security verification: SEC-009.
