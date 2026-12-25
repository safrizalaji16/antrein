# ADR-0003: Browser Authentication and Session Topology

- **Status:** Accepted
- **Date:** 2026-08-02
- **Decision owners:** Antrein engineering
- **Related backlog task:** ARCH-003
- **Depends on:** ADR-0001, ADR-0002
- **Supersedes:** The unresolved session-topology recommendation in `DESIGN.md` §19/§42; it preserves the opaque-session direction and makes its transport, TTL, CSRF, origin, rotation, and revocation behavior concrete.

## Context

Antrein's staff, supervisor, and administration workflows need browser authentication before protected features can be implemented. The PRD requires HTTPS, expiring and revocable internal sessions, RBAC, rate-limited login, authentication audit, and protection of personal data. The design recommends opaque server-side access/refresh sessions in secure cookies, but leaves cookie domains, same-site deployment, exact TTLs, CSRF behavior, refresh rotation, and local/staging/production origins unresolved.

The selected frontend is Next.js App Router and the authoritative business API is Go. The browser must not receive a long-lived credential through JavaScript-readable storage, Next.js must not become a second session authority, and revocation must be effective without waiting for a signed token to expire.

## Decision

### 1. One browser origin and one authentication authority

Use a **same-origin reverse proxy** in local, staging, and production environments:

| Environment | Browser origin example | Edge routing | Upstream services |
|---|---|---|---|
| Local development | `https://antrein.localhost` | `/api/v1/*` to Go; every other route to Next.js | Go at `http://127.0.0.1:8080`, Next.js at `http://127.0.0.1:3000` |
| Staging | `https://staging.antrein.example` | `/api/v1/*` to Go; every other route to Next.js | Private staging services |
| Production | `https://antrein.example` | `/api/v1/*` to Go; every other route to Next.js | Private production services |

The `.example` hostnames are reserved documentation examples, not a claim about the final purchased domain. Deployment work replaces them with approved hostnames while preserving one exact browser origin per environment. Local development uses a trusted local TLS certificate and a TLS-capable gateway; it does not weaken production cookie flags to accommodate plain HTTP.

The Go API is the sole issuer and validator of internal access sessions, refresh sessions, and CSRF context. Next.js does not mint, sign, refresh, or independently interpret an authentication credential. Public customer ticket capabilities remain a separate mechanism and never become internal sessions.

The browser calls relative URLs under `/api/v1` with same-origin credentials. The edge proxy:

- terminates HTTPS and redirects HTTP before application routing;
- routes `/api/v1/*` to Go and all application routes to Next.js;
- replaces rather than appends security-sensitive forwarded headers;
- supplies trusted host, scheme, and client-address metadata only from the trusted proxy boundary; and
- keeps direct Go and Next.js upstream ports off the public network.

### 2. Opaque credential generation and storage

Internal browser credentials are opaque values, not self-contained claims:

- Generate access and refresh credentials independently with a CSPRNG and at least **256 bits** of entropy, encoded as unpadded base64url.
- Store only `HMAC-SHA-256(SESSION_TOKEN_PEPPER, raw_credential)` plus session metadata in PostgreSQL. Compare digests in constant time. Raw credentials exist only long enough to set the response cookie.
- Keep access rows and refresh rows in a session family with user ID, issued time, last-used time, idle/absolute expiry, consumed/replaced time, revocation time/reason, and safe audit metadata.
- Validate the access credential against PostgreSQL on every protected API request. Redis or process memory may not own session validity; no positive cache may delay revocation.
- **No JWT** or other browser-verifiable bearer format is used for internal sessions.
- Never place access or refresh credentials in a JSON body, URL, DOM, `localStorage`, `sessionStorage`, IndexedDB, analytics, error report, trace, or log.
- Never derive authorization from a frontend role claim. The Go API loads active user, permission, and location scope for the validated session.

`SESSION_TOKEN_PEPPER` replaces the ambiguous `SESSION_SIGNING_KEY` placeholder in `DESIGN.md` for this opaque-session design. It is an independent secret supplied by the environment secret manager and never stored in PostgreSQL.

### 3. Cookie contract

The Go API sets these cookies:

| Cookie | Purpose | Required attributes |
|---|---|---|
| `__Host-antrein-access` | Short-lived opaque access credential | `Secure`; `HttpOnly`; `SameSite=Lax`; `Path=/`; Domain attribute is omitted; Max-Age no longer than 15 minutes |
| `__Secure-antrein-refresh` | Rotating refresh credential | `Secure`; `HttpOnly`; `SameSite=Lax`; `Path=/api/v1/auth`; Domain attribute is omitted; Max-Age no longer than remaining refresh idle/absolute lifetime |
| `__Host-antrein-csrf` | JavaScript-readable signed double-submit value; not an authentication credential | `Secure`; deliberately not `HttpOnly`; `SameSite=Strict`; `Path=/`; Domain attribute is omitted; expiry bounded by its pre-auth/session context |
| `__Host-antrein-preauth` | Short-lived opaque context for login CSRF protection | `Secure`; `HttpOnly`; `SameSite=Strict`; `Path=/`; Domain attribute is omitted; Max-Age 10 minutes |

The access and refresh cookies are always `HttpOnly`. The CSRF cookie is readable only because the frontend must copy it into an `X-CSRF-Token` header; it provides no authority without the matching pre-auth/session context and authentication credential.

Cookie names and attributes are identical across environments because every environment uses HTTPS. Host-only cookies prevent staging, production, unrelated subdomains, or a compromised sibling subdomain from sharing or overwriting session state. The refresh cookie deliberately uses `__Secure-` rather than `__Host-` so its path can be narrowed to `/api/v1/auth`.

Cookie deletion repeats the original cookie name, path, Secure/SameSite behavior, omits Domain, sets an empty value, and sets `Max-Age=0`. Authentication responses include `Cache-Control: no-store`; intermediaries must not cache `Set-Cookie`, session, or CSRF responses.

### 4. Expiration policy

Server-side timestamps are authoritative even when a stale cookie remains in a browser:

- **Access lifetime:** 15 minutes from issuance.
- **Refresh idle lifetime:** 30 minutes from the most recent successful refresh or login.
- **Session-family absolute lifetime:** 12 hours from successful login, regardless of activity.
- **Pre-auth CSRF context:** 10 minutes.
- **Remember-me session:** not offered in MVP.

A successful refresh sets the next refresh idle expiry to the earlier of `now + 30 minutes` and the family's absolute expiry. It never extends the 12 hours limit. Cookie Max-Age is bounded to the same remaining server lifetime. Expired sessions return a generic `401` result, clear matching cookies where possible, and require a new login when refresh is no longer valid.

These are security/usability defaults for internal queue operations, not legal retention periods. Changing these values requires security review, configuration validation, and session-lifecycle tests; a deployment may shorten but must not lengthen them without a superseding decision.

### 5. Authentication endpoint contract

The initial same-origin endpoints are:

| Endpoint | Behavior |
|---|---|
| `GET /api/v1/auth/csrf` | Issues/refreshes the 10-minute pre-auth context and signed CSRF cookie, or returns a session-family-bound CSRF value for an active family. Response is `no-store`. |
| `POST /api/v1/auth/login` | Requires login CSRF controls, rate limiting, generic credential errors, and JSON. On success it discards pre-auth state, creates a new session family, rotates CSRF context, and sets access/refresh cookies. |
| `GET /api/v1/auth/session` | Validates the access session and returns the current user plus server-derived capabilities/location scopes, never credentials. Response is `no-store`. |
| `POST /api/v1/auth/refresh` | Requires the refresh cookie and full CSRF controls. Atomically consumes it and issues a new access/refresh pair. |
| `POST /api/v1/auth/logout` | CSRF-protected and idempotent. Identifies the current family from a valid access or refresh context, revokes it when present, and always clears all four cookies using their exact paths even when the server-side family is already expired/revoked. |
| `POST /api/v1/auth/logout-all` | CSRF-protected. Revokes every active family for the authenticated user, writes audit data, and clears local cookies. |

Login success may return the same safe session view as the session endpoint, but credentials remain cookies only. Authentication failures use a stable generic envelope and do not reveal whether an account exists, is disabled, or has a specific role.

### 6. Refresh rotation and replay response

`POST /api/v1/auth/refresh` performs one PostgreSQL transaction that locks the refresh row/session family, verifies active user and expiry, marks the presented refresh credential consumed, invalidates the prior access credential, and inserts the replacement access/refresh digests before commit.

Every refresh credential is single-use. A request presenting a consumed or replaced refresh credential is **refresh-token reuse**. The server cannot safely determine whether the old credential came from an attacker or a racing legitimate tab, so detection:

1. revokes the entire session family, including its current replacement credentials;
2. clears cookies in the response;
3. returns a generic `401` requiring fresh login; and
4. emits a redacted security audit event and metric without the credential.

The frontend prevents ordinary races with one in-flight refresh promise per tab and cross-tab coordination through `BroadcastChannel`. It broadcasts only session-version/logout notifications, never credentials. A failed mutation is retried only when it carries an approved `Idempotency-Key`; GET/HEAD requests may be retried once after successful refresh. Strict replay detection is not weakened with a grace credential.

### 7. CSRF and request-origin controls

`SameSite=Lax` is defense in depth, not the only CSRF control. Every state-changing internal endpoint, including login, refresh, logout, and logout-all, requires all of the following:

1. an exact `Origin` match against the configured browser origin, comparing scheme, host, and port without suffix or wildcard matching;
2. `Sec-Fetch-Site: same-origin` from supported browsers and rejection of `cross-site`; a missing header is rejected for the browser-only internal mutation surface unless a separately authenticated non-browser API is approved;
3. `Content-Type: application/json` for JSON mutations, with simple HTML form content types rejected; and
4. a valid `X-CSRF-Token` header that exactly matches the CSRF cookie and passes signed double-submit validation.

The signed double-submit value contains a random nonce, issue time, and HMAC bound to the server-known context: the `__Host-antrein-preauth` value before login or the current session-family ID after login. The HMAC uses `CSRF_SECRET`; comparison is constant-time. A naive unbound double-submit token is not accepted. CSRF state rotates after login and any new session family. It expires with its context and is cleared on logout.

GET/HEAD/OPTIONS endpoints do not mutate authenticated user, session-family, authorization, or queue/domain state. The CSRF bootstrap GET is the narrow exception that issues a non-authorizing pre-auth cookie/context; it cannot log in, refresh, revoke, or change product data. Any endpoint that changes authenticated or domain state must not use GET. XSS can bypass browser CSRF defenses, so React escaping, a restrictive CSP, dependency review, and the prohibition on unsanitized HTML remain required.

### 8. CORS policy

Because the browser and API share one exact origin, **CORS is disabled** for the internal browser API in local, staging, and production. Normal responses do not emit `Access-Control-Allow-Origin` or credential-sharing CORS headers. Cross-origin browser requests fail closed.

A future separate API origin, mobile client, partner API, or sibling-subdomain frontend requires a new security/architecture decision. It must use an explicit origin allowlist and separate client authentication model; wildcard origin/headers/methods are never combined with browser credentials.

### 9. Next.js and Go responsibilities

- Browser code calls relative `/api/v1` URLs. It keeps the CSRF value only in the cookie/in-memory request path and never copies an authentication credential into JavaScript storage.
- Next.js Server Components that need the session call the Go session endpoint server-side, deliberately forward only the incoming Cookie header to the trusted internal API, and use `cache: no-store`. They never serialize raw cookies into props, HTML, RSC payloads, logs, or cache keys.
- Next.js `proxy.ts` may perform an optimistic cookie-presence redirect for UX. It must not parse the opaque token or treat presence as authorization. Every protected data load/action is validated by Go.
- Next.js Route Handlers and Server Actions do not become a second BFF session issuer. If later used for UI-boundary orchestration, they preserve origin/CSRF requirements and delegate authentication/authorization to Go.
- The Go API validates the edge-provided host/proto only from known proxy addresses. Direct untrusted forwarded headers never satisfy HTTPS or origin checks.

### 10. Logout, revocation, and security events

Revocation is checked during every access validation and is effective immediately at the API:

- Logout revokes the current session family.
- Logout-all revokes all families for the user.
- Password change/reset revokes all existing families and requires login again.
- User disable/delete or security lock revokes all families in the same transaction as the state change where practical.
- Role, permission, or location-grant changes revoke all affected user families so stale capabilities cannot persist.
- Refresh-token reuse revokes the entire affected family.
- Idle expiry, absolute expiry, and administrative revocation are terminal; no cookie can reactivate the family.

Revocation/logout endpoints are idempotent. Audit events record actor/user/family identifiers, reason, request ID, time, safe source metadata, and outcome, but never raw or derived credential digests. IP address and user agent are risk/audit signals, not hard session bindings that would break legitimate network or browser updates.

### 11. Failure and client behavior

- Protected API calls return `401` for missing, expired, invalid, or revoked authentication and `403` only for an authenticated user lacking capability/scope.
- The frontend performs at most one refresh attempt after an access-expired response. If refresh fails, it clears local session UI state and navigates to login without an infinite retry loop.
- Session/user responses and protected SSR output are private and `no-store` unless a later review proves a cache partition safe.
- A PostgreSQL outage makes protected authentication unavailable; Redis outage does not change session truth.
- Clock calculations use server UTC and reject invalid TTL configuration at startup.
- Sensitive action pages revalidate capabilities after refresh and before mutation; frontend visibility never replaces API authorization.

## Security review by environment

Before protected workflows are accepted, automated/API/E2E tests must cover local, staging, and production-equivalent configuration:

- HTTPS redirect and trusted-proxy behavior; spoofed forwarded headers are ignored.
- Exact cookie names, host-only behavior, paths, `Secure`, `HttpOnly`, SameSite, Max-Age, and exact-path deletion.
- No credential appears in JSON, HTML, browser storage, URLs, logs, analytics, cache, or error reports.
- Missing, malformed, expired, mismatched, cross-origin, wrong-port, same-site-but-cross-origin, and replayed CSRF requests fail.
- Credentialed CORS and wildcard-origin attempts fail; internal responses have no CORS opt-in headers.
- Access expiry, refresh idle expiry, 12-hour absolute expiry, single-use rotation, concurrent refresh, and refresh-token reuse behave as decided.
- Current logout, logout-all, password change, role/location change, user disable, and administrative revocation become effective immediately.
- Next.js optimistic redirects never grant API access, SSR calls use `cache: no-store`, and session-derived pages do not leak between users.
- Safe GET retry versus idempotency-protected mutation retry is verified.

Security review must use reserved or approved test accounts and must not capture real credentials in screenshots, traces, fixtures, or reports.

## Rejected alternatives

- **JWT access/refresh tokens in browser storage:** rejected because browser-readable bearer credentials increase XSS exposure and self-contained validity complicates immediate revocation.
- **Access token in `localStorage`, `sessionStorage`, IndexedDB, JavaScript state persisted across reloads, URL, or JSON:** rejected. Authentication credentials are HttpOnly cookies only.
- **One long-lived cookie without rotation:** rejected because theft would retain authority until a long expiry and replay could not be detected.
- **Separate `app.*` and `api.*` browser origins:** rejected for MVP because it adds credentialed CORS, preflight, cross-origin cookie, and CSRF complexity without a product requirement.
- **Parent-domain cookies:** rejected because a sibling or abandoned subdomain expands the attack surface. Domain attribute is omitted.
- **Plain HTTP local development with relaxed cookie names/flags:** rejected because it would validate a different security topology from staging/production.
- **SameSite alone as CSRF protection:** rejected because same-site is broader than same-origin and browser/application edge cases require origin and token controls.
- **Naive double-submit CSRF cookie:** rejected in favor of an HMAC-bound signed double-submit value.
- **Refresh replay grace token:** rejected because replay detection must revoke compromised families; clients coordinate refresh instead.
- **Next.js-owned session plus Go-owned session:** rejected because two authorities create inconsistent revocation and authorization.
- **Positive Redis session cache:** rejected initially because stale cache entries could delay immediate revocation. Performance may be revisited only with proven invalidation behavior.

## Consequences

### Positive

- The browser never exposes a long-lived internal credential to JavaScript.
- PostgreSQL-backed opaque credentials provide immediate logout, disable, and role-change revocation.
- One browser origin eliminates credentialed CORS from the MVP and makes local/staging/production behavior equivalent.
- Short access lifetime plus single-use refresh rotation limits credential replay and detects reuse.
- CSRF protection covers login and refresh as well as ordinary mutations.
- Go remains the single authentication/authorization authority while Next.js can render authenticated UX safely.

### Trade-offs and risks

- Every protected request performs a PostgreSQL session lookup; database availability is required for authentication.
- A 30-minute idle and 12-hour absolute limit may require staff to sign in again during unusual shifts; security review is required before lengthening them.
- Strict refresh reuse detection can log out a legitimate family after a poorly coordinated multi-tab race; client coordination and concurrency tests are mandatory.
- Local TLS and a same-origin gateway add setup work.
- A JavaScript-readable CSRF value does not protect against XSS, so CSP and output safety remain necessary.
- Exact final deployment hostnames/provider remain unresolved, but cannot change the selected same-origin shape silently.

## Verification sources

The architecture/security review on 2026-08-02 used:

- OWASP Session Management Cheat Sheet: <https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html>
- OWASP CSRF Prevention Cheat Sheet, including signed double-submit and Fetch Metadata: <https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html>
- OWASP Authentication Cheat Sheet: <https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html>
- MDN `Set-Cookie` and cookie-prefix rules: <https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie>
- MDN credentialed CORS behavior: <https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CORS>
- Next.js App Router authentication guidance: <https://nextjs.org/docs/app/guides/authentication>
- RFC 9700 / BCP 240 refresh-token replay detection and rotation guidance (applied by analogy to Antrein's opaque refresh credentials): <https://datatracker.ietf.org/doc/rfc9700/>

The selected 15-minute access, 30-minute idle, and 12-hour absolute lifetimes are Antrein engineering risk decisions; the sources require bounded server-side expiration but do not prescribe these exact values.

## Follow-up

- SETUP-003/SETUP-008 create the local same-origin HTTPS gateway and documented origins without exposing upstream ports.
- DB-003/AUTH-001 create session-family/access/refresh persistence, indexes, expiry, digest, rotation, and revocation behavior.
- AUTH-002/AUTH-004 implement login, refresh, logout, session, CSRF, origin, and rate-limit middleware.
- AUTH-005/AUTH-006 apply permission and location scope and revoke affected families on capability changes.
- SETUP-010 creates the relative frontend API client, no-store session loader, refresh mutex/cross-tab coordination, and CSRF header behavior.
- SEC-002/SEC-005 add focused CSRF, CORS, cookie, session-expiry, rotation/reuse, and revocation tests.
- Deployment approval replaces documentation hostnames with actual local/staging/production origins while preserving exact same-origin routing.
- Any cross-origin browser API, third-party identity provider, mobile/partner client, longer TTL, browser-readable auth credential, parent-domain cookie, or independent Next.js session authority requires a superseding security decision.
