# Deferred Proposal: AWS Jakarta Deployment, Backup, and Observability Baseline

- **Status:** Deferred on 2026-08-02 — not authoritative; project owner selected a zero-cost local-only baseline for now
- **Original date proposed:** 2026-08-02
- **Related backlog task:** ARCH-005
- **Supersedes:** None
- **Related decisions:** ADR-0001, ADR-0003, ADR-0004, `PRIVACY_POLICY_V1`, `CHANNEL_POLICY_V1`

## Context

Antrein requires an approved environment/provider matrix before runtime configuration, protected endpoints, local/cloud infrastructure, security modeling, deployment, backup, and operations work can be completed. The MVP target is at least 99.5% monthly availability, 1,000 active tickets per location/day, sub-five-second status propagation, automatic encrypted backups, and tested restoration.

The current repository contains no cloud infrastructure or application. Peak requests, locations, concurrent officers, SSE connections, organization ownership, and final pilot schedule remain unconfirmed. This ADR therefore selects a bounded pilot baseline and verification gates; it does not claim measured capacity or production readiness.

Indonesia is the approved primary jurisdiction in `PRIVACY_POLICY_V1`. AWS is selected only in **AWS Asia Pacific (Jakarta)**, region **`ap-southeast-3`**, which AWS documents as Indonesia with **three Availability Zones**. Customer content, logs, secrets, backups, and metrics stay in this region under this version. A region-wide outage remains an accepted residual risk because cross-border/cross-Region processing has not been approved.

## Decision

Use an AWS multi-account deployment in `ap-southeast-3`, with:

- containerized Next.js, Go API/realtime, and Go worker processes on **Amazon ECS on AWS Fargate**;
- immutable OCI images in **Amazon ECR**;
- same-origin public routing through **Application Load Balancer**, **AWS Certificate Manager**, **Amazon Route 53**, and **AWS WAF**;
- **Amazon RDS for PostgreSQL**, major **PostgreSQL 18**, as authoritative storage;
- **Amazon ElastiCache** recorded but **disabled at launch**, preserving ADR-0004;
- **AWS Secrets Manager** and customer-managed **AWS KMS** keys;
- **Amazon CloudWatch Logs**, **Amazon CloudWatch Metrics**, dashboards, alarms, and Logs Insights as the launch observability/error-tracking stack;
- RDS automated PITR plus **AWS Backup** cross-account daily recovery points in the same Jakarta Region;
- source-controlled infrastructure using AWS CloudFormation; and
- **GitHub Actions** with AWS **OpenID Connect** federation and environment approval—no long-lived AWS access keys.

No Sentry, Datadog, hosted Grafana, external log processor, cross-Region replica, customer-notification provider, or Redis cluster is approved at launch. Additions require a reviewed ADR and, where data leaves Indonesia, the transfer approval required by `PRIVACY_POLICY_V1`.

## Provider matrix

| Dependency | Approved provider/service | Launch configuration | Explicit boundary/fallback |
|---|---|---|---|
| Compute and orchestration | Amazon ECS on AWS Fargate | Linux/ARM64 where images and dependencies pass compatibility tests; service tasks in private subnets across at least two AZs | No EC2/Kubernetes. Failed tasks restart through ECS; no process-local truth. |
| Container registry | Amazon ECR | Immutable digest-addressed images, scan-on-push, lifecycle policy | Build once and promote the same digest; registry outage blocks deployment, not running queues. |
| Managed PostgreSQL | Amazon RDS for PostgreSQL | PostgreSQL 18, latest staging-qualified 18.x minor; production Multi-AZ DB instance; encrypted gp3 storage; deletion protection | PostgreSQL is authoritative. No Redis/memory failover. Scale instance/storage only after measured evidence. |
| Optional Redis | Amazon ElastiCache | Provisioning **disabled at launch** | PostgreSQL-backed operation and three-second polling fallback remain valid; enabling Redis requires ADR-0004 scale evidence and review. |
| DNS | Amazon Route 53 | Organization-owned hosted zone and records | Registrar ownership remains organizational; DNS recovery/runbook and renewal alert required. |
| TLS certificate | AWS Certificate Manager | Public certificate on ALB, automatic renewal, TLS 1.2 minimum security policy | Customer traffic is HTTPS only. Certificate/renewal alarm is mandatory. |
| Load balancer | Application Load Balancer | Multi-AZ, HTTP→HTTPS redirect, path routing, health checks, access logs without query strings/cookies | ALB termination to private SG-restricted targets is accepted for pilot; database connections still enforce TLS. |
| Edge protection | AWS WAF | Managed baseline rules plus bounded IP/request-rate rules, count mode before block | WAF is abuse defense, not authorization or correctness. False positives have rollback/runbook. |
| Secret manager | AWS Secrets Manager | Separate secrets per environment/purpose; rotation workflow; ECS retrieval by least-privilege task role | No secret value in GitHub, image, CloudFormation parameter output, log, ticket, or repository. |
| Encryption keys | AWS KMS | Separate customer-managed keys for production data/secrets/logs and backup account; rotation and grants reviewed | Key loss/disablement is an incident; two-person break-glass and recovery evidence required. |
| Central logs | Amazon CloudWatch Logs | KMS encryption; structured JSON; app logs 30 days; security/auth/infrastructure logs 90 days | No customer PII, credentials, public token, request body, or unbounded stack/context. |
| Metrics/dashboards/alerts | Amazon CloudWatch Metrics, dashboards, alarms, SNS | AWS resource metrics plus bounded application EMF/custom metrics; incident email contains no customer data | Metrics cannot use customer/ticket/public-token/high-cardinality labels. |
| Error tracking | CloudWatch Logs Insights, JSON error fingerprints, metric/log alarms | Redacted category, fingerprint, release, service, route template, environment, request ID, safe stack | No Sentry at launch. Error grouping supports diagnosis but does not store request bodies/PII. |
| Backup orchestration/storage | RDS automated backups and AWS Backup | 35-day PITR; daily cross-account same-Region copy; encrypted dedicated vault with Vault Lock | Primary PITR plus independent-account recovery; no cross-Region copy. |
| CI/CD identity | GitHub Actions environments + AWS OIDC/STS | Short-lived, repository/environment/ref-bound roles; production manual approval; action pins by full commit SHA | **no long-lived AWS access keys**; staging and production roles/accounts are separate. |
| Infrastructure definition | AWS CloudFormation | source-controlled infrastructure stacks, reviewed change sets, drift detection | No console-only resource/change; emergency change must be captured and reviewed immediately. |

AWS service availability must be rechecked with the official Regional Services table and account quotas before the first CloudFormation apply. A service appearing in Jakarta is not proof that every instance family, minor engine version, or optional feature is available to the account.

## Environment and account boundaries

Use AWS Organizations/IAM Identity Center with separate AWS accounts as resource, IAM, quota, and billing boundaries:

| Environment | Boundary | Data | Availability/cost posture |
|---|---|---|---|
| Local development | Developer machine with Docker Compose PostgreSQL and optional disabled Redis | Generated fixtures only; no cloud/prod secrets | Best effort; no cloud RPO/RTO. Local reset is expected. |
| Cloud staging | Dedicated non-production AWS account and domain | **synthetic data only**; production data must never be copied, restored, logged, or exported here | Normally single-AZ/smaller RDS and one task/service; temporarily clone production topology for failover/load/restore rehearsal. |
| Cloud production | Dedicated production AWS account/domain/VPC/database/secrets/KMS keys | Approved pilot customer and operational data only | Multi-AZ edge/database; bounded always-on tasks; deletion protection; strict change approval. |
| Security/backup | Dedicated log-security/backup AWS account | Organization management logs and encrypted cross-account recovery points only | No application runtime; write access restricted; restore role is separate and time-bound. |

A management/billing account owns AWS Organizations but runs no workload. Root users have hardware MFA, no routine access, organization-controlled contacts, and break-glass procedures. Human access uses attributable IAM Identity Center roles; no shared IAM users or standing administrator keys.

Development, staging, production, and security/backup have separate databases, VPCs, domains, secrets, credentials, KMS keys, log groups, backup vaults, budgets, deployment roles, and alert routing. Production cannot depend on staging resources. Staging cannot reach production database/secrets. Shared source code and image digest promotion are allowed; shared mutable runtime state is not.

## Production topology and networking

- One VPC spans at least two Jakarta AZs.
- Public subnets contain only the internet-facing ALB and one cost-bounded NAT Gateway at pilot start. The NAT Gateway is not on the inbound request/database path; its loss may delay image pulls, external egress, and replacement-task startup and is an accepted pilot residual risk.
- Fargate tasks and RDS use private subnets. Security groups allow ALB→frontend/API, application→RDS, and approved egress only. RDS has no public address.
- S3 uses a gateway VPC endpoint where applicable; further interface endpoints are added only after cost/availability measurement or when required to remove NAT dependence.
- ALB terminates TLS 1.2+ with ACM. Plain HTTP redirects to HTTPS. HSTS and application security headers follow ADR-0003.
- RDS sets **`rds.force_ssl=1`**, validates the AWS RDS CA, encrypts storage/snapshots with KMS, and exposes no internet route.
- Frontend runs two active tasks distributed across AZs. The Go worker runs one restartable task because PostgreSQL jobs/outbox are durable.
- ADR-0004 permits **one active realtime-serving replica**. One Go API service handles REST/SSE at launch; ECS restarts/replaces it across AZs. During deployment, blue/green target-group switching ensures only one API revision receives realtime traffic. Browser three-second polling fallback covers drain/restart/failover.
- Horizontal active API/SSE replicas are not enabled until Redis fan-out or another measured ADR-approved mechanism exists. Frontend scaling does not alter queue truth.
- Migration runs as a separate one-shot Fargate task with a migration DB role; API/worker roles cannot execute DDL.
- Task filesystem is ephemeral. All durable queue/session/audit/outbox state is PostgreSQL; no local disk becomes authoritative.

A single NAT Gateway and one active API/realtime task are deliberate pilot cost/ADR tradeoffs. Availability evidence may require two NAT gateways, private endpoints, or revised realtime topology before broader launch.

## Availability and capacity assumptions

The product SLO remains **99.5% monthly availability**, equivalent to approximately **3 hours 39 minutes** maximum unavailability in a 30-day month. Vendor SLAs are supporting inputs—not a guarantee of Antrein availability. AWS currently documents 99.99% service commitments for qualifying Multi-AZ ECS/Fargate and ELB usage and 99.95% for RDS Multi-AZ, subject to each SLA's terms.

Availability SLI measures successful eligible critical customer/staff HTTP operations over total eligible operations at the edge; synthetic probes cover booking-readiness, public ticket read, login readiness, queue reads, and display status. Planned maintenance still consumes the product error budget unless product/operations explicitly publishes a separately approved exclusion.

Initial production assumptions pending real pilot inputs:

- one organization;
- one pilot location;
- up to 1,000 active tickets/location/day;
- no claimed RPS, staff, report, or SSE ceiling beyond tested evidence;
- two frontend tasks, one active API/realtime task, and one worker task;
- starting RDS class `db.t4g.small`, Multi-AZ, 20 GiB gp3 with storage autoscaling ceiling 100 GiB, subject to Jakarta availability and staging qualification; and
- Redis remains absent.

Before production approval, load tests must determine peak booking/call/read RPS, concurrent staff, active SSE connections, DB pool/wait/CPU/storage/IOPS, worker lag, ALB targets, memory/CPU, and cost. If the starting class or one API misses SLO, scale or revise the ADR—do not relax correctness or silently claim capacity.

## Backup, restore, RPO, and RTO

### Production recovery objectives

| Scenario | RPO target | RTO target | Mechanism/limit |
|---|---:|---:|---|
| RDS instance/AZ failover | Zero committed transaction loss expected from synchronous Multi-AZ replication | 15 minutes service recovery target | RDS Multi-AZ failover is documented as typically 60–120 seconds, but clients/pools/readiness and validation receive a wider target. |
| Application task/image failure | Zero committed database loss | 15 minutes | ECS replacement/rollback; clients reconcile; pending PostgreSQL jobs resume. |
| Accidental/corrupt database change using primary PITR | At most **five minutes** | At most **four hours** to restore, validate minimum operation, and cut over | RDS 35-day PITR to a new instance; never overwrite the source. |
| Production-account compromise using independent backup | At most 24 hours | At most eight hours | Daily cross-account recovery point in security/backup account, same Jakarta Region. |
| Entire Jakarta Region unavailable | No committed cross-Region objective | No committed RTO | **no cross-Region replication** under this policy; service remains unavailable until Jakarta recovers. Requires privacy/legal/provider ADR before regional DR. |

### Backup controls

- RDS automated backups/PITR retain exactly **35 days**, matching `PRIVACY_POLICY_V1` backup lifecycle.
- AWS Backup creates one daily RDS recovery point and a **cross-account** copy into a KMS-encrypted vault in the security/backup account in the **same Jakarta Region**, retained 35 days.
- The destination vault uses Vault Lock governance mode during implementation/rehearsal; before pilot production, move to compliance mode with a documented grace period and an exact approved 35-day retention guard after legal/privacy and restore evidence confirm it will not defeat expiry or legal-hold procedure.
- Backup IAM separates create/copy, delete/retention, and restore permissions. Ordinary application/deployment roles cannot enumerate, copy, restore, alter retention, or delete backups.
- Backup success, copy completion, age of latest restorable time/recovery point, retention drift, vault changes, and restore tests emit alerts.
- No backup leaves `ap-southeast-3`. Cross-Region copies are disabled.

### Restore proof

Perform a real encrypted **isolated restore** before pilot and **quarterly** thereafter. Restore into a quarantined temporary network/account boundary with no public endpoint, notification provider, customer export, or production credentials. Use synthetic staging backup for normal rehearsals; production recovery-point access is break-glass and requires incident/legal approval.

The test records source recovery point, requested/restored timestamps, measured RPO/RTO, KMS/key access, schema/migration version, row counts, constraints, checksum/sample integrity, queue sequence uniqueness, audit/outbox presence, login/session invalidation choice, application readiness, booking/check-in/call/complete synthetic workflow, and cleanup. Destroy restored compute/database within 24 hours after evidence is retained. A failed/overdue restore test blocks pilot/release readiness.

Staging target is RPO 24 hours and RTO eight hours. Development has no durability commitment. Minimum recovery means authoritative ticket/queue operations, authentication, audit/outbox, public reads, and visual display can operate and reconcile—not merely that PostgreSQL accepts connections.

## Observability and error tracking

CloudWatch is the launch system of record for operational telemetry in Jakarta:

- `log/slog` structured JSON includes UTC timestamp, level, service, environment, release/image digest, request ID, safe route template, safe actor/location identifiers where allowed, duration, outcome, and redacted error category.
- Application log groups retain **30 days**; authentication/security/RDS/WAF/ALB/CloudTrail operational security groups retain **90 days**, aligned with `PRIVACY_POLICY_V1`.
- Logs use KMS encryption and explicit retention. They contain **no customer PII**, raw phone/name, credential, cookie, authorization/CSRF value, public capability, request/response body, SQL values, export data, or customer-derived metric label.
- Unexpected errors emit one normalized event at the boundary with category, stable code fingerprint, release, request ID, safe stack frames, and causal status. Repository/service/handler layers do not duplicate the same error.
- **CloudWatch Logs Insights** groups error fingerprints and supports incident queries. Metric filters/log alarms page sustained new fingerprints, panic/recovery, migration failure, and security classes. This satisfies launch error tracking without exporting data to Sentry.
- CloudWatch Metrics uses AWS resource metrics plus bounded application EMF/custom metrics. Labels are enumerated and low-cardinality; no ticket/user/public token/request ID appears as a metric dimension.
- Required dashboards/alarms cover ALB availability/5xx/p95, ECS desired/running tasks and CPU/memory/restarts, RDS CPU/connections/storage/IO/replica/failover, DB-pool saturation, request errors/latency, booking/call failures, SSE connections/gaps/reconnect, polling degradation, worker/outbox/dead-letter lag, backup/copy/restore health, certificate expiry, WAF blocks, clock skew, and cost.
- Alerts route through regional SNS to an organization-controlled operations email; payloads contain service/environment/alarm/runbook links only and no customer data.
- Every page-worthy alarm has severity, owner, threshold/window, dedupe/cooldown, runbook, and recovery condition. Alarm-state tests run in staging. Alert receipt alone is not incident resolution evidence.
- Tracing/X-Ray and external APM are deferred until metrics/log evidence proves need and privacy/cardinality/cost review approves them.

## Secrets, access, and delivery identity

- GitHub Actions exchanges repository/environment-bound OIDC tokens for short-lived STS sessions. Trust policies pin organization/repository, protected environment/ref, and audience. Workflow/action dependencies are pinned by full commit SHA.
- Staging and production use different deploy roles in different accounts. Production requires a protected GitHub environment and authorized manual reviewer.
- CI builds once, scans/tests, pushes an immutable ECR digest, deploys staging, records checks, and promotes that same digest to production. It never rebuilds a different artifact for production.
- Runtime task roles, execution roles, migration roles, deploy roles, backup roles, restore roles, read-only operations, security audit, and break-glass administration are separate and least privilege.
- Database application, worker, migration, reporting, backup/restore, and support roles are separate. Runtime roles cannot alter schema or modify/delete immutable audit rows beyond approved insertion.
- Secrets Manager values are retrieved at runtime/launch, never rendered as CloudFormation output or GitHub secret. Rotation is tested in staging before production; task redeployment/pool reconnect is part of rotation.
- KMS and secret policy changes, role assumptions, production deployments, backup deletion/restore, and break-glass access are audited. Break-glass requires two authorized people, a case ID, time limit, and immediate revocation/review.
- CloudFormation change sets and drift detection govern source-controlled infrastructure. No routine console mutation is accepted.

## Cost ceiling and financial controls

The pilot AWS planning ceiling is **USD 300 per calendar month** across production, staging, and security/backup accounts, excluding tax and one-time domain registration but including compute, RDS, storage/IO, ALB, WAF, NAT, ECR, Secrets/KMS, CloudWatch, backups/copies/restore tests, DNS, and data transfer.

This is a governance ceiling, not a provider quote or promise that unmeasured load fits it. Before provisioning, Platform/Operations must save a dated AWS Pricing Calculator estimate with Jakarta prices, quantities, traffic/storage assumptions, taxes/exclusions, and at least 30% headroom. The architecture requires reapproval if the estimate exceeds USD 300 or cannot meet 99.5%/recovery objectives within it.

Financial controls:

- AWS Budget actual/forecast alerts at **USD 150** (50%), **USD 240** (80%), and USD 300 (100%).
- AWS Cost Anomaly Detection alerts Platform/Operations and Finance on material daily/service anomalies.
- Mandatory tags: `application=antrein`, `environment`, `owner`, `cost-center`, `data-classification`, and source stack.
- Staging runs minimum resources and can be scheduled down when not testing; production database, backups, security logs, alarms, DNS/TLS, and required availability resources are never automatically stopped.
- Budget actions **must not automatically stop production**, delete/expire backups early, disable logs/alarms/security controls, or reduce required redundancy. At most they may deny creation of unapproved new resource classes after human review.
- No Savings Plan, Reserved Instance, Enterprise/Business Support, Marketplace product, or annual commitment is purchased until at least 30 days of measured pilot use and explicit Finance approval.
- Cost review is weekly during pilot and monthly afterward. Forecast breach opens a capacity/cost decision; it does not silently weaken security, recovery, privacy, or correctness.

## Operational ownership and escalation

| Area | Accountable owner | Operational duties | Approval/escalation |
|---|---|---|---|
| Platform/Operations | Named platform/operations owner and deputy | CloudFormation, ECS/ALB/Route53/ACM, deploys, on-call, runbooks, availability, restore coordination | Production change/release authority; pages primary then deputy. |
| Database owner | Named backend/database engineer and deputy | RDS version/config, pools, migration review, performance, backups, restore validation | Schema/destructive/restore cutover needs peer plus Operations approval. |
| Security | Named security/privacy owner and deputy | IAM/SCP, KMS/secrets, WAF, logs, break-glass, incidents, privacy/residency | Key/role/retention/cross-border changes require Security approval. |
| Finance | Named budget owner and deputy | Budget, forecast, anomaly, invoice/tax and commitment review | Spend over USD 300 or prepaid commitment requires Finance approval. |
| Product/service operations | Named pilot operations owner | Maintenance/customer impact, manual queue fallback, pilot hours and SLO communication | Service-impacting maintenance and residual-risk acceptance. |

Names and personal contact details belong in access-controlled operations configuration, not this public repository. Every critical area needs a primary and deputy before production. There is no assumption of AWS Business Support; Platform/Operations owns first response under Basic Support unless a later budget decision changes it.

Escalation severity:

- SEV-1: authoritative queue unavailable/corrupt, suspected PII/key compromise, failed recovery during live service—immediate page and incident command.
- SEV-2: sustained SLO breach, backup stale/failed, worker/outbox blocked, one critical redundancy lost—page within 15 minutes.
- SEV-3: degraded optional realtime/voice/notification with REST/display fallback—business-hours response unless impact rises.

## Data residency, privacy, and exit strategy

AWS states customers choose Regions for customer-content storage and that content is not moved outside chosen Regions except for customer-initiated services or legal obligations. Antrein therefore restricts selected data services, logs, keys, backups, and restore tests to `ap-southeast-3`. This is not a legal conclusion; processor terms, DPA, subprocessor register, controller identity, and deployment record still require privacy/procurement completion before production.

- No cross-Region replication, log export, backup copy, external APM, external notification provider, or support-data upload is enabled.
- AWS support cases must use redacted metadata and never attach customer data, secrets, database dumps, or raw logs without incident/privacy authorization.
- AWS service configuration and retention are versioned against `PRIVACY_POLICY_V1`.
- Availability-Zone redundancy does not survive a whole Jakarta regional outage. That residual risk is explicitly accepted only for MVP/pilot; no RPO/RTO is claimed for regional disaster.

Exit/portability:

- Build provider-neutral OCI images and keep application/domain code free of AWS SDK dependencies except narrow infrastructure adapters.
- Use standard PostgreSQL SQL, migrations, `pg_dump`/restore validation, and avoid proprietary database extensions unless a later ADR approves them.
- Keep source-controlled infrastructure, configuration schema, dashboards/alarms catalog, backup/restore evidence, DNS inventory, and runbooks.
- At least annually and before material contract change, test logical export from a restored isolated database and document provider migration steps.
- Exporting customer data to another region/provider requires approved transfer and encrypted controlled migration; this ADR does not authorize it.
- Decommission only after DNS cutover, restore evidence, legal/retention confirmation, backup expiry/hold handling, key/secret revocation, log retention, and billing/resource inventory closure.

## Verification gates

Before ARCH-005 can be treated as implemented infrastructure or production-ready, downstream tasks must provide:

1. Official Jakarta service/instance/feature availability and quota capture from the target accounts.
2. Dated AWS Pricing Calculator estimate below the USD 300 ceiling with headroom and Finance sign-off.
3. CloudFormation lint/security scan, reviewed change set, non-production apply, drift check, and destroy/recreate evidence.
4. Account/VPC/subnet/security-group reachability tests proving public ALB only, private tasks/RDS, no public DB, and TLS/`rds.force_ssl=1`.
5. ECR digest promotion, action SHA pins, OIDC trust negative tests, no static AWS keys, and least-privilege role simulation.
6. Staging deployment with `/healthz`, `/readyz`, migration, graceful shutdown, active SSE drain/reconnect, and three-second polling fallback.
7. Production-like temporary two-AZ/Multi-AZ rehearsal: task/AZ loss, RDS failover, ALB target loss, rollback/forward fix, and measured SLO impact.
8. RDS encrypted backup/PITR, cross-account copy, Vault Lock/retention/access tests, and one real isolated restore **before pilot** with measured five-minute/four-hour objectives and minimum queue workflow.
9. CloudWatch retention/KMS/cardinality/PII fixtures, error fingerprint grouping, dashboard and every critical alarm/runbook/notification test.
10. Cost tags, USD 150/USD 240/USD 300 actual+forecast alerts, anomaly alert, and proof that budget controls cannot stop production or backups.
11. Operations/security/database/finance ownership, deputies, incident access, break-glass, maintenance, restore, and regional-outage tabletop review.
12. Source hash and repository validation proving PRD/AGENTS/DESIGN remain unchanged.

No document-only validation substitutes for real staging provisioning, failover, restore, alert, load, security, privacy, and cost evidence.

## Consequences and residual risks

### Positive

- One provider/region gives a coherent low-operations MVP stack with managed compute, database, keys, observability, and backup.
- Jakarta residency aligns the baseline with the approved Indonesian privacy policy.
- Multi-account and cross-account backup boundaries reduce production compromise/blast radius.
- RDS Multi-AZ and ALB/ECS across AZs support the 99.5% objective while PostgreSQL remains authoritative.
- CloudWatch avoids exporting telemetry to an additional processor.
- OCI/PostgreSQL/CloudFormation records and narrow adapters keep an exit path.

### Negative and accepted residual risk

- AWS concentration and CloudFormation increase provider coupling.
- One active API/realtime replica can briefly interrupt REST/SSE during replacement; polling helps client freshness but cannot make mutations available.
- One NAT Gateway can delay replacement tasks during its AZ/service issue.
- Jakarta regional outage has no alternate region and no committed RTO/RPO.
- Multi-account IAM/KMS/backup operations require disciplined ownership and automation.
- CloudWatch error grouping is less specialized than Sentry/APM.
- USD 300 is not proven until a calculator estimate and measured pilot workload exist.
- Starting instance/task sizes are hypotheses, not capacity claims.

These risks are acceptable for a bounded pilot only when all verification gates pass. Broader/multi-location launch triggers availability, cost, support, realtime scale, and regional DR review.

## Rejected alternatives

- **Single VPS/Docker Compose production:** cheaper but rejected for unmanaged database/backup/failover, weak blast-radius controls, and harder 99.5% evidence.
- **Kubernetes/EKS:** rejected for MVP operational complexity and cost without demonstrated scheduling/platform need.
- **AWS Lambda/API Gateway:** viable for some APIs but rejected because long-lived SSE, Go API topology, worker lifecycle, connection pooling, and deployment behavior are clearer on ECS.
- **Amazon Aurora:** capable but rejected until measured scale/failover needs justify additional complexity/cost over RDS Multi-AZ.
- **Google Cloud/Azure/Indonesian VPS:** viable alternatives but rejected to avoid a split stack after AWS Jakarta satisfies selected services; exit constraints preserve future reconsideration.
- **Sentry/Datadog/Grafana Cloud:** rejected at launch to avoid another processor/region/cost; CloudWatch provides minimum centralized error/log/metric capability.
- **Cross-Region Singapore DR:** rejected because `PRIVACY_POLICY_V1` requires explicit cross-border mechanism and approval; no such approval exists.
- **Redis at launch:** rejected by ADR-0004 absent horizontal fan-out/scale evidence.
- **One AWS account for all environments:** rejected because production/non-production/backup isolation and independent recovery are acceptance requirements.
- **Automatic budget shutdown:** rejected because it could violate availability, backup, audit, security, and customer operations.

## Sources

- [AWS Regions — Jakarta is `ap-southeast-3`, Indonesia, three AZs](https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html)
- [AWS Regional Services table](https://aws.amazon.com/about-aws/global-infrastructure/regional-product-services/)
- [AWS Data Privacy FAQ — customer-selected Region](https://aws.amazon.com/compliance/data-privacy-faq/)
- [AWS Organizations multi-account best practices](https://docs.aws.amazon.com/organizations/latest/userguide/orgs_best-practices.html)
- [AWS ECS/Fargate SLA](https://aws.amazon.com/ecs/sla/)
- [AWS Elastic Load Balancing SLA](https://aws.amazon.com/elasticloadbalancing/sla/)
- [Amazon RDS SLA](https://aws.amazon.com/rds/sla/)
- [RDS Multi-AZ failover — typically 60–120 seconds](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.Failover.html)
- [RDS backup retention — 0 to 35 days](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html)
- [RDS point-in-time restore](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_PIT.html)
- [RDS for PostgreSQL version calendar](https://docs.aws.amazon.com/AmazonRDS/latest/PostgreSQLReleaseNotes/postgresql-release-calendar.html)
- [AWS Backup feature/Region availability](https://docs.aws.amazon.com/aws-backup/latest/devguide/backup-feature-availability.html)
- [AWS Backup restore-testing pricing](https://aws.amazon.com/backup/pricing/)
- [ECS network-security practices and ACM/ALB TLS](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/security-network.html)
- [ECS secrets guidance](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/specifying-sensitive-data.html)
- [CloudWatch Logs retention policy values](https://docs.aws.amazon.com/AmazonCloudWatchLogs/latest/APIReference/API_PutRetentionPolicy.html)
- [CloudWatch log filters, metrics, and Insights](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/FilterAndPatternSyntax.html)
- [CloudWatch Container Insights for ECS/Fargate](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/ContainerInsights.html)
- [AWS Budgets](https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html)
- [AWS Cost Anomaly Detection](https://docs.aws.amazon.com/cost-management/latest/userguide/manage-ad.html)
- [GitHub Actions OIDC for AWS](https://docs.github.com/actions/deployment/security-hardening-your-deployments/configuring-openid-connect-in-amazon-web-services)
- [AWS Fargate pricing](https://aws.amazon.com/fargate/pricing/)
- [RDS PostgreSQL pricing](https://aws.amazon.com/rds/postgresql/pricing/)
- [CloudWatch pricing](https://aws.amazon.com/cloudwatch/pricing/)

Provider pages and prices can change. Account-specific Regional availability, quotas, taxes, support, discounts, and exact Jakarta price calculation must be captured again immediately before provisioning.

## Approval

Approval is pending. An authorized owner must confirm authority for operations/platform, security/privacy, database recovery, and Finance, then either:

- approve ADR-0005 exactly as proposed, including AWS Jakarta, the USD 300 ceiling, no cross-Region DR, one active API/realtime replica, RDS Multi-AZ/PITR, cross-account same-Region backup, CloudWatch, and stated residual risks;
- request line-by-line review;
- approve with enumerated changes; or
- defer ARCH-005 and keep dependent infrastructure/security work unresolved.

After approval, record roles/date without credentials or personal contact data, update ADR indexes/backlog, run `python3 scripts/validate-adr-0005.py`, and execute positive/negative repository validation.