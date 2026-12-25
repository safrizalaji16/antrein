# Architecture Decision Records

ADRs record accepted architecture decisions and explicit deferrals. Product/operations and privacy decisions use versioned policy records but are indexed here because implementation must trace all of them together. Repository validators prove consistency, not stakeholder approval.

| Decision | Status | Owner | Date | Supersedes | Implementation/evidence |
|---|---|---|---|---|---|
| [ADR-0001](0001-go-backend-toolchain.md) — Go backend toolchain | Accepted | Antrein engineering | 2026-08-02 | None | `backend/go.mod`, process lifecycle tests, `scripts/validate-adr-0001.py` |
| [ADR-0002](0002-frontend-toolchain.md) — Frontend toolchain | Accepted | Antrein engineering | 2026-08-02 | None | `frontend/package.json`, `pnpm-lock.yaml`, shell tests/build, `scripts/validate-adr-0002.py` |
| [ADR-0003](0003-browser-authentication-session-topology.md) — Browser authentication/session topology | Accepted | Antrein engineering/security | 2026-08-02 | DESIGN §19/§42 recommendation | `scripts/validate-adr-0003.py`; `backend/internal/auth`, `backend/test/integration/access_test.go` |
| [ADR-0004](0004-sse-realtime-and-redis-scope.md) — SSE and Redis launch scope | Accepted | Antrein engineering/operations | 2026-08-02 | DESIGN §21/§42 recommendation | `scripts/validate-adr-0004.py`; `backend/internal/realtime`, `frontend/src/lib/api/live.ts` |
| [ADR-0005](0005-free-local-development-and-deferred-production.md) — Free local baseline | Accepted for non-production development only | Project direction; production owners unresolved | 2026-08-02 | None | `scripts/validate-adr-0005.py --interim`; `ARCH-005` remains Blocked |
| [ADR-0006](0006-security-refresh-and-mvp-additions.md) — Security refresh and MVP additions | Proposed, implemented | Antrein engineering; approval by the project owner pending | 2026-12-26 | Version pins of the two toolchain records | `make check`, `make audit`, `make e2e` |
| [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) — Queue operating policy | Approved | Authorized product/operations decision-maker | 2026-08-02 | Illustrative defaults and unresolved queue questions | `scripts/validate-doc-001.py`; audit reason catalog |
| [`PRIVACY_POLICY_V1`](../policies/data-retention.md) — Data retention/privacy | Approved baseline with production entries still required | Authorized Indonesian legal/organizational privacy owner | 2026-08-02 | Unresolved retention/privacy baseline | `scripts/validate-doc-002.py`; production privacy register remains required |
| [`CHANNEL_POLICY_V1`](../product-decisions/channels.md) — Launch channels/public display | Approved | Authorized product/operations/privacy/procurement/accessibility decision-maker | 2026-08-02 | Unresolved channel/OTP/voice questions | `scripts/validate-doc-003.py`; `NOTIFY-010` remains Blocked |

Production provider selection remains deferred: ADR-0005 is not production approval, and the AWS Jakarta document remains a non-authoritative proposal.

The canonical cross-source trace is the [Open Questions Register](../architecture/open-questions-register.md). It maps all PRD §23 and DESIGN §42 questions to an approval or an explicit release boundary, including implementation/configuration/test/documentation evidence.

## Lifecycle

1. Use sequential, zero-padded filenames (`0007-short-title.md`).
2. Record status, date, owner, related task, context, decision, rejected alternatives, consequences, verification, and follow-up.
3. Do not edit historical rationale to disguise a changed decision. Add a superseding ADR/policy version and update this table plus the Open Questions Register.
4. Approval belongs to the named decision authority. Engineering validation cannot self-approve product, operations, privacy, legal, procurement, accessibility, recovery, finance, or production architecture choices.
5. No decision record may override `PRD.md` or `AGENTS.md`; conflicts block dependent work until explicitly reconciled.
