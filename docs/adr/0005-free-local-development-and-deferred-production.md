# ADR-0005: Free Local Development Baseline and Deferred Production Providers

- **Status:** Accepted for non-production development only
- **Date:** 2026-08-02
- **Related backlog task:** ARCH-005 — remains Blocked
- **Supersedes:** None
- **Deferred proposal:** [AWS Jakarta production baseline](../proposals/arch-005-aws-jakarta-production.md)

## Context

ARCH-005 asks Antrein to select hosting, managed PostgreSQL, secrets, backup, logs, metrics, error tracking, environment separation, recovery objectives, ownership, and cost limits for a future pilot. An AWS Jakarta proposal was prepared, but the project owner explicitly selected the zero-cost option for now: **“Local Docker Compose + GitHub Actions/GHCR gratis; tanpa deployment publik dulu.”**

Research performed on 2026-08-02 found no zero-cost provider combination that honestly meets all production acceptance criteria at once: Indonesia residency, managed PostgreSQL, 99.5% target evidence/SLA, 35-day PITR, independent encrypted backup, tested restoration, production observability, and sustainable operation without an expiring credit.

The repository therefore needs a safe free baseline that enables implementation and tests without silently redefining a free preview as production. This ADR deliberately does **not** complete ARCH-005.

## Decision

Adopt a **USD 0 non-production baseline**:

1. Run the Next.js frontend, Go API/realtime process, Go worker, PostgreSQL 18, and optional-disabled Redis locally using Docker Compose or equivalent local processes.
2. Use generated/synthetic fixtures only. Do not copy, restore, import, enter, or expose production/customer data.
3. Keep Redis disabled by default, preserving ADR-0004.
4. Use repository tests and local smoke/integration tests as the initial quality gate.
5. Use GitHub Actions only within the repository owner's included free allocation and GitHub Container Registry (GHCR) only under its currently included terms.
6. Do not configure a payment method, paid runner, paid package storage, paid cloud resource, public preview, staging environment, or production environment under this decision.
7. Do not provision AWS, OCI, Render, Supabase, Aiven, Neon, Vercel, Google Cloud, or another public runtime under this ADR.
8. Do not claim availability, durability, RPO, RTO, residency, disaster recovery, security certification, or production readiness from the local baseline.

The public staging/production providers remain deferred. Redis disabled at launch remains the default. The previously drafted AWS Jakarta architecture is preserved as a **deferred, non-authoritative proposal**, not as an approved provider decision.

## Free baseline matrix

| Dependency | Approved now | Cost guard | Boundary |
|---|---|---|---|
| Application runtime | Developer workstation, local Docker Compose/processes | USD 0; existing hardware only | Non-production, local access only |
| PostgreSQL | Local PostgreSQL 18 container pinned by immutable image digest once implemented | USD 0 | Disposable generated/synthetic data; not managed PostgreSQL |
| Redis | Local container definition may exist but remains disabled by default | USD 0 | Never authoritative; ADR-0004 remains controlling |
| Container build | Local Docker-compatible engine | USD 0 | Reproducible image build; no production registry guarantee |
| CI | GitHub Actions standard hosted runner within included free minutes | USD 0 hard guard | No paid/large runner; workflow stops when allowance is unavailable |
| Container registry | GHCR within currently included storage/bandwidth terms | USD 0 hard guard | Images are development artifacts, not an approved production supply chain |
| Secrets | Generated local development values from ignored local environment files | USD 0 | No real credential/customer secret; never commit or log values |
| Logs/error diagnosis | Structured stdout/stderr and local test output | USD 0 | No centralized retention, paging, or production error-tracking claim |
| Metrics | Local test metrics/profiling only | USD 0 | No production SLI/SLO monitoring claim |
| Backup | Optional disposable local dump solely to test schema export/restore mechanics | USD 0 | Not a durable backup, not PITR, no customer data, no RPO/RTO |
| Public DNS/TLS/WAF | None | USD 0 | No public endpoint |
| Staging | None | USD 0 | Synthetic CI tests are not called staging |
| Production | **Deferred/unapproved** | No spending authorized | ARCH-005 remains Blocked |

## Cost controls

The authorized ceiling for this interim baseline is **USD 0**.

- GitHub Actions usage must remain inside the account's included allocation. GitHub documents 2,000 minutes/month for GitHub Free private repositories and free standard runners for public repositories, but the actual repository/account allowance must be checked before enabling CI.
- Paid Actions usage, paid runners, paid artifact/package overage, paid GHCR use, and paid cloud use are disabled/not authorized.
- No workflow may rely on automatic overage billing. If a free allowance is exhausted, CI waits until reset or runs locally.
- GHCR terms can change; current inclusion is not a perpetual guarantee. A pricing/terms recheck is required before first publish and periodically afterward.
- Existing developer hardware, electricity, internet, domain registration, and labor are not represented as provider charges; “USD 0” means no newly authorized provider spend, not that development has no economic cost.

## Environment, data, and access boundaries

### Local development

- Generated fixtures only; use clearly fake names/phone numbers/locations.
- No production/customer database dumps, screenshots, logs, cookies, public capability tokens, credentials, or support data.
- Local services bind to loopback by default. LAN/public binding requires a separate reviewed decision.
- Development secrets are random per setup, excluded by `.gitignore`, and safe to discard. Examples contain placeholders only.
- Database volume is disposable. Reset/reseed is supported and must not be mistaken for backup recovery.

### GitHub Actions/GHCR

- CI receives no production/customer secrets because no production provider exists.
- Use least-privilege `GITHUB_TOKEN` permissions, SHA-pinned third-party actions, dependency review, artifact retention limits, and no secret printing.
- Integration tests start an ephemeral PostgreSQL service/container with synthetic fixtures, run migrations/tests, and destroy it with the runner.
- Images should be addressed by digest after publish. Public/private package visibility must follow repository policy and must not expose source/secrets.
- CI logs/artifacts must contain no credentials, customer data, public capability tokens, or database dumps.

There is no cloud staging, no public demo, no pilot, and no production account under this decision.

## Why free providers are not approved for production

| Option researched | Useful free capability | Production blocker for Antrein |
|---|---|---|
| OCI Always Free, Indonesia North (Batam) | VM, load balancer, object storage, logging/monitoring | No Free Tier SLA/support; PostgreSQL would be self-managed; capacity/account-idle risk; no proven 35-day PITR/restore objective |
| Aiven PostgreSQL Free | Managed single-node PostgreSQL, backup, 1 CPU/1 GB RAM/1 GB disk | No 99.99% SLA, no HA, max 20 connections, limited/no fixed network controls; Aiven may move region/configuration or power off inactive free service |
| Supabase Free | Managed PostgreSQL developer project | Can pause after inactivity; downloadable backups unavailable on Free; PITR/production controls not included |
| Render Free | Free web service/PostgreSQL preview | Render says not for production; service sleeps after 15 minutes; free PostgreSQL expires after 30 days |
| AWS Free Plan | Up to USD 200 credits | Expires at six months or credit exhaustion; target Fargate/RDS Multi-AZ/backup architecture is not permanently free |
| Google Cloud Free | Cloud Run allowance and trial credits | Cloud SQL PostgreSQL is trial/paid rather than permanent Always Free; complete production stack not USD 0 |
| Vercel Hobby | Next.js-friendly personal preview | Restricted to non-commercial personal use; does not supply the Go worker/managed PostgreSQL/recovery architecture |
| Neon Free | Managed PostgreSQL development database | No Indonesia region (nearest researched region Singapore); free availability/recovery does not meet production policy |

These services may be reconsidered for synthetic preview only through a new explicit decision. None is silently enabled by this ADR.

## Unresolved production decision

ARCH-005 cannot be completed until authorized operations/platform, security/privacy, database recovery, and Finance owners approve a production matrix that includes:

- public compute/orchestration and immutable artifact registry;
- Indonesia-compatible managed PostgreSQL and version/extension policy;
- DNS, TLS termination, network boundaries, WAF/rate protection, secrets and encryption keys;
- separate development, staging, production, and backup/security boundaries;
- encrypted backups, retention, independent recovery copy, restore testing, RPO and RTO;
- centralized logs, metrics, error tracking, alarms, retention, privacy and ownership;
- availability architecture and measured capacity path for the 99.5% target;
- CI/CD identity and production approval/rollback process;
- regional-disaster/data-transfer stance and exit strategy;
- named primary/deputy operational ownership; and
- a nonzero or otherwise credible sustainable cost ceiling.

Until then:

- ARCH-005 is **Blocked**;
- provider-dependent deployment/backup/observability tasks remain unresolved or blocked by their dependency graph;
- no pilot/customer launch is authorized;
- documentation/testing may proceed only where its dependencies do not require a production provider; and
- the local baseline must never be described as production-like availability or recovery evidence.

## Verification

The interim baseline validator must prove:

- this ADR is explicitly non-production and local-only;
- the provider spend ceiling is USD 0;
- production/staging/public deployment is absent;
- synthetic-only data and loopback defaults are explicit;
- GitHub Actions/GHCR use has no overage authorization;
- local logs/dumps are not represented as centralized observability or durable backups;
- the paid AWS proposal is marked deferred/non-authoritative; and
- ARCH-005 remains Blocked in `TASK.md`.

`python3 scripts/validate-adr-0005.py --interim` validates this interim record and should pass. Running `python3 scripts/validate-adr-0005.py` without `--interim` is the production-completion gate and must fail while providers remain deferred.

## Consequences

### Positive

- Development can continue without provider charges.
- Local Postgres exercises real SQL, migrations, locking, and transaction behavior.
- CI and image work can be designed without prematurely adopting a production cloud.
- No customer data is sent to a free external provider.
- The deferred AWS research remains available for future comparison.

### Negative and accepted limitations

- No shared/public environment exists.
- No managed PostgreSQL, HA, centralized observability, production secret manager, independent backup, or incident paging exists.
- No 99.5% availability, RPO, RTO, or disaster-recovery claim is possible.
- Local environment differences may hide provider/network/IAM issues.
- GitHub free allowances and GHCR terms can change or be exhausted.
- ARCH-005 and provider-dependent work cannot be completed.

## Sources

- [GitHub Actions billing and free usage](https://docs.github.com/billing/managing-billing-for-github-actions/about-billing-for-github-actions)
- [GitHub Actions limits — GitHub Free included minutes](https://docs.github.com/en/actions/reference/limits)
- [GitHub Packages/GHCR billing](https://docs.github.com/en/billing/concepts/product-billing/github-packages)
- [OCI Free Tier FAQ — no SLA/support and account/capacity limitations](https://www.oracle.com/cloud/free/faq/)
- [OCI public regions — Indonesia North (Batam)](https://www.oracle.com/cloud/public-cloud-regions/)
- [Aiven PostgreSQL Free limitations](https://aiven.io/docs/products/postgresql/concepts/pg-free-tier)
- [Supabase production checklist/free-plan availability](https://supabase.com/docs/guides/deployment/going-into-prod)
- [Render Free limitations](https://render.com/docs/free)
- [AWS Free Plan limits](https://aws.amazon.com/free/free-tier-faqs/)
- [Google Cloud free program](https://cloud.google.com/free)
- [Vercel Hobby restrictions](https://vercel.com/docs/plans/hobby)
- [Neon regions](https://neon.com/docs/introduction/regions)

Provider terms change. Recheck official terms immediately before enabling any external service.

## Approval record

- **2026-08-02 — project direction:** The user explicitly selected “Local Docker Compose + GitHub Actions/GHCR gratis; tanpa deployment publik dulu (direkomendasikan).”
- This records the non-production zero-cost direction only.
- It is **not** represented as authorization for production operations, security/privacy processing, database recovery, a paid budget, public deployment, or acceptance of production residual risks.
- Production approval remains unresolved; therefore ARCH-005 remains Blocked.
