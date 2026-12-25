# Antrein Data Retention and Privacy Policy

- **Status:** Approved
- **Date proposed:** 2026-08-02
- **Date approved:** 2026-08-02
- **Approved by:** Authorized Indonesian legal/organizational privacy owner
- **Policy version:** `PRIVACY_POLICY_V1`
- **Primary jurisdiction:** Indonesia
- **Related backlog task:** DOC-002
- **Source constraints:** PRD §13.2 and §14; AGENTS §13–§14; DESIGN §20, §30, §32, and §42

> This is the approved privacy-by-design and retention baseline. It does not certify legal compliance, replace deployment-specific Indonesian legal advice, or authorize production processing before the deployment-specific controller identity, processing bases, privacy contact, processors, and required impact assessment are recorded.

## Authority, jurisdiction, and limits

`PRIVACY_POLICY_V1` uses Indonesia and **UU Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi** (UU PDP) as the primary legal baseline. The official source lists the law as in force. The policy translates its purpose limitation, transparency, security, retention, deletion, data-subject rights, accountability, and breach-notification duties into implementation constraints for Antrein.

The organization deploying Antrein is the data **controller** because it decides why and how queue data is processed. Hosting, notification, observability, and support vendors act only as documented **processor** parties under written instructions. A vendor that independently changes purpose or processing becomes responsible for that processing under applicable law.

Before production, the organizational owner must record in a deployment privacy register:

- controller legal identity and Indonesian privacy contact;
- each processing purpose and approved Article 20 legal basis;
- every processor/subprocessor, region, data class, and contract;
- whether the deployment provides a public service or otherwise triggers a statutory privacy-officer requirement;
- whether scale, monitoring, special data, children, or new technology requires a privacy impact assessment;
- approved request-verification and incident-notification contacts; and
- any sector-specific law requiring a longer period than this baseline.

The application must fail production-readiness review when those deployment entries are absent. Consent is not silently used as the legal basis for every core queue operation. Optional marketing or external notification consent is separate, specific, recorded, and revocable.

## Privacy principles and processing inventory

Antrein applies:

- **data minimization:** collect only data required for the approved queue purpose;
- **purpose limitation:** do not repurpose queue data for marketing, profiling, advertising, employee surveillance, or model training;
- **storage limitation:** attach a deterministic `retention_due_at` to each retained class;
- **accuracy:** provide correction workflows and preserve immutable historical events rather than rewriting history;
- **security and confidentiality:** encrypt protected fields, mask by default, and enforce least privilege;
- **transparency:** show an Indonesian privacy notice naming fields, purpose, basis, periods, processors, rights, and contact before submission;
- **accountability:** record processing, privileged access, exports, policy changes, rights requests, deletion, holds, and incidents; and
- **privacy by default:** no customer PII on public displays, realtime hints, metrics, URLs other than the opaque capability itself, or analytics labels; **no customer PII in logs**.

Approved MVP collection is limited to customer display name, normalized phone, privacy-notice/terms evidence, queue/service/location/date, status/timestamps, source, policy versions, and operational reason codes. IP address and user agent are personal data when retained and are limited to security/audit purposes. Internal-user name/login/contact and scoped actor identifiers are protected account data.

There is **no third-party advertising**, cross-service customer profiling, customer PII in analytics, or sale of data. Raw request/response bodies are not logged.

## Data-class retention schedule

The earliest applicable expiry controls unless a documented legal hold or longer mandatory sector law applies. “Delete” includes replicas and derived stores under operational control; backup handling is defined separately.

| Data class | Owner and purpose | Approved retention | Expiry action |
|---|---|---|---|
| Customer identity and contact PII | Controller privacy owner; ticket delivery, support, duplicate prevention | Active ticket lifetime plus **90 days after terminal status** | Delete name/phone ciphertext, normalized phone, phone HMAC, display alias, and customer-linked service fields; create only approved aggregates first. |
| Active and terminal queue tickets | Queue operations owner; authoritative queue state and short support/dispute window | Active while nonterminal; terminal record through 90 days after terminal status | Delete individual ticket and customer-linkable read model after aggregate generation unless held. |
| Queue events | Operations/audit owner; transition history and incident support | Through 90 days after terminal status | Delete customer-linkable event chain; retain only separately approved redacted audit and aggregates. |
| Consent/privacy-notice evidence | Privacy owner; prove notice/version and optional consent | Through 90 days after terminal status | Delete customer-linked evidence; retain de-identified policy-version totals only. |
| Audit records | Security/privacy owner; accountability and investigation | **24 months** from event | Delete; IP address and user agent are irreversibly removed after 90 days even while the redacted audit row remains. Legal hold may suspend expiry. |
| Application and security logs | Operations/security owner; reliability and incident detection | Application logs **30 days**; security/authentication logs 90 days | Automatic deletion from primary and central logging; logs never contain secrets, raw tokens, request bodies, names, or phone numbers. |
| Aggregate reports | Operations owner; capacity, fairness, and service trend analysis | **36 months** from aggregate period end | Delete aggregate partitions; suppress any cell count below 10 and prevent drill-down to individual tickets. |
| Generated exports | Requesting authorized owner; time-bounded offline analysis | Signed URL 15 minutes; encrypted object **24 hours** | Hard-delete object and cached copy; retain only redacted export audit for 24 months. |
| Idempotency records | API owner; safe retry and conflict detection | **24 hours** from first accepted key | Delete key digest, response snapshot, and any embedded public capability. |
| Outbox and dead letters | Worker owner; reliable event processing and incident replay | Published outbox **seven days**; dead letters 30 days | Delete after consumer completion/incident window; PII is prohibited in outbox payloads. |
| Notification content and attempts | Notification owner; delivery and failure analysis | Encrypted recipient/body until seven days after terminal status or 30 days after creation, whichever is earlier; redacted delivery metadata 90 days | Delete recipient and body; retain channel/type/status/provider code without PII until metadata expiry. |
| Support cases | Privacy/support owner; resolve verified customer request | 12 months after case closure | Delete free text and customer linkage; retain de-identified case category/count in aggregate reports. Attachments are prohibited. |
| Internal-user account PII | Security/organization owner; workforce access and incident handling | Active account plus 90 days after deactivation | Delete contact/login profile; retain a non-human-readable actor reference in redacted audit for the remaining 24 months. |
| Database backups | Operations/security owner; disaster recovery | Encrypted rolling backups **35 days** and **seven days of point-in-time recovery** | Provider-enforced expiry; no indefinite/manual backup copies. A quarterly restore test verifies deletion replay before service. |
| Deletion/request ledger | Privacy owner; prove request, deletion, restore suppression, and notification | 24 months after case/deletion completion | Delete pseudonymous ledger entry; ledger contains no name, phone, raw token, or request payload. |

Configuration/master data without personal data follows operational lifecycle rather than this schedule. A field that can identify a person alone or in combination cannot be reclassified as non-personal merely because direct names were removed.

## Customer PII and special-category boundary

Customer name and phone are general personal data. IP address, user agent, precise queue context, and service selection may become identifying when combined. They receive the same least-privilege handling.

`PRIVACY_POLICY_V1` does not approve collection of **specific personal data**, including health, biometric, genetic, criminal, financial, or **child data**. Self-service MVP booking is for adults. A deployment serving minors or collecting any specific category requires a separate approved processing purpose, guardian/consent mechanism where applicable, data map, privacy impact assessment, retention schedule, access policy, and legal review before the field exists.

Unstructured “notes” fields, identity-document numbers, photographs, scans, and **document uploads are prohibited**. Service-specific custom fields default to disabled and require schema-level type, purpose, owner, basis, access, masking, and retention approval. Free-text fields must never become an escape hatch for sensitive data.

## Phone encryption, hashing, and masking

Phone handling is split by purpose:

1. Normalize to **normalized E.164** on validated input.
2. Produce a duplicate-detection digest with **HMAC-SHA-256** and a dedicated versioned HMAC key.
3. Encrypt the normalized phone and customer display name with envelope **AES-256-GCM**, a unique nonce, authenticated context, and a versioned data-encryption key protected by a **managed KMS**.
4. Use **separate keys** for field encryption, phone HMAC, public-token digest, and deletion-ledger matching. Keys are not stored with plaintext data or committed to source control.
5. Rotate keys at least annually and immediately on suspected compromise or administrator departure. Re-encryption is resumable, audited, and keeps old decrypt-only versions only until migration/retention finishes.

The default UI mask is `••••••1234`; fewer than four available digits remain fully masked. Queue officers see only the customer display alias and masked phone. Full reveal requires `customer_pii.read`, assigned-location scope, a **mandatory support case ID**, reason, just-in-time approval, and an audit event. Public ticket responses do not return full phone or full legal name. Reports, exports, audit JSON, realtime data, metrics, and logs never receive the plaintext phone.

## Public ticket capability lifecycle

The public ticket identifier is a bearer capability, not an internal ID or a short booking code.

- Generate **at least 256 bits** with Go `crypto/rand` and encode as unpadded **base64url**.
- The **raw public token is never stored** in PostgreSQL, logs, analytics, audit, outbox, notification status, or support notes. Store only a versioned HMAC-SHA-256 digest under the dedicated token key.
- Return the raw value once in the customer URL. Use `Referrer-Policy: no-referrer`, `Cache-Control: no-store`, no third-party resources, and route-template logging so the value does not leak.
- Expire access **seven days after terminal status**. A failsafe expires any nonterminal capability no later than eight days after its service date and alerts on the invalid lifecycle.
- Rotate on suspected disclosure or authorized support action. Rotation requires scoped support authority and reason; the **old token is invalidated immediately**, and the replacement is delivered only through the verified support flow.
- No low-entropy lookup code, queue number, phone suffix, or internal UUID can substitute for the capability.
- A **public token alone is insufficient** to obtain a personal-data export, reveal a full phone, alter privacy choices, or submit a rights request as verified identity.

Expired/rotated token requests return the same generic not-found response as unknown tokens. Token expiration does not itself delete the ticket; the retention schedule does.

## Anonymization and deletion jobs

A PostgreSQL-backed **daily deletion job** evaluates immutable terminal/event timestamps and `retention_due_at`. It uses bounded batches, row locks, deterministic reason codes, retries, and is **idempotent**. Redis or in-memory state never controls deletion.

Before deleting an individual ticket, the job may produce approved operational aggregates that:

- contain no ticket/customer/public capability/phone/actor identifier;
- bucket exact timestamps and durations to the minimum useful precision;
- suppress a cell count below 10;
- prevent drill-down or joins back to support/audit/customer records; and
- pass an automated re-identification-risk check defined by the privacy owner.

“Anonymized” means **irreversible** with reasonably available means: erase name/phone ciphertext, all search/HMAC values, token digest, customer aliases, service-specific values, exact customer timestamps not required in aggregates, and cross-store links. Replacing a name with a stable ID is pseudonymization, not anonymization, and remains subject to retention.

The same transaction records a PII-free deletion event and a **deletion suppression ledger** entry. Request-driven deletion queues the required customer notification through the verified case channel before recipient erasure; delivery evidence stores no recipient/content. If a lawful exception or hold blocks deletion, the system records the basis, scope, reviewer, and next review rather than pretending deletion succeeded.

Failures alert operations; successful deletion metrics contain counts only. Ordinary support cannot reverse deletion, and terminal data is never restored from cache or Redis.

## Data-subject requests

Antrein supports access/copy, correction, withdrawal of optional consent, restriction/termination, deletion/destruction, processing-history information, and complaint/escalation according to UU PDP and applicable exceptions.

A request is recorded immediately with a case ID. **Public token alone is insufficient** identity proof. MVP verification uses an authorized privacy-support operator performing a **manual callback** to the registered phone and confirming non-public ticket context. If callback is unavailable, the subject may verify in person under the organization's approved procedure; Antrein records verification outcome only and retains **no government-ID copy**.

The controller processes applicable access, correction, withdrawal/restriction, and notification duties within **3 x 24 hours** from receipt of a valid request as required by the relevant UU PDP provisions. The same 3 x 24 hours is the internal target for an eligible deletion request. Within that period the controller either completes the action and notifies the subject, or gives a documented lawful refusal/hold/verification deficiency and escalation route.

Exports include only the verified subject's data and processing history, redact other people and security-sensitive internals, use an encrypted object plus a signed download URL, and follow the 15-minute/24-hour expiry. Every request, verifier, decision, export, correction, restriction, deletion, exception, and notification is audited without copying the submitted PII into audit JSON.

## Legal hold

Only the designated legal/privacy owner may create a **legal hold**. It must name a case ID, legal basis, exact data classes/subjects/date scope, owner, start, review date, and expected release. Blanket or indefinite holds are prohibited.

- Holds are **reviewed every 90 days** and expire unless affirmatively renewed with evidence.
- A hold suspends destruction only for matching data; it never broadens access, purpose, export, or processor rights.
- Nonmatching data continues through normal deletion.
- When released, overdue data is processed by the next daily deletion job and the release is audited.
- A hold does not suppress a subject response; the controller explains the applicable lawful exception without revealing protected investigation information.

## Backup expiry and restore propagation

Production backups use provider-managed encryption, separate restricted credentials, immutable access controls, automated **35 days** expiry, and seven days of point-in-time recovery. Manual exports are not backups and follow the 24-hour export rule. Backup keys and backup data are separated and recoverable through controlled break-glass procedures.

Expired personal data may remain only inside an inaccessible unexpired disaster-recovery backup until that backup's automatic expiry. It is not restored to ordinary use. Every restore into an isolated environment must:

1. deny customer/internal traffic;
2. restore the current deletion suppression ledger separately;
3. **reapply deletion** and token/session revocation before readiness;
4. verify no expired export/notification/log data becomes available;
5. record counts and evidence without PII; and
6. pass the **quarterly restore test** before the environment is destroyed.

Backup retention cannot be extended ad hoc. A legal hold requiring preserved backup material needs written legal/privacy approval, isolated inventory, encryption, explicit expiry, and 90-day review.

## Support access and exports

Support access is denied by default. Full customer PII reveal uses a **just-in-time** elevation lasting no more than **30 minutes**, assigned-location/customer scope, mandatory support case ID, reason, approver, and audit. Support may not query the production database directly, share accounts, use customer data in chat/tickets, or download bulk data.

Emergency break-glass access requires an incident ID, two-person approval where available, automatic expiry, session recording where lawful, and next-business-day privacy/security review. Ordinary application roles cannot update or delete audit records.

Generated CSV/report exports require the narrow report permission and location scope, exclude customer name/phone/public token by default, encrypt at rest, use a single-purpose signed download URL valid 15 minutes, and are deleted after 24 hours. Export generation, download, expiry, and deletion are audited. Email attachments and public object URLs are prohibited.

## Security incidents and notification

Suspected personal-data confidentiality, integrity, or availability failure opens a security/privacy incident immediately. The controller preserves necessary evidence under scoped hold, contains exposure, rotates affected tokens/keys, identifies data/subjects/processors, and documents recovery.

For a qualifying failure, the controller prepares written notice to affected subjects and the competent institution **within 3 x 24 hours after discovery**, consistent with UU PDP Article 46. The notice describes the exposed personal data, when/how it occurred, and handling/recovery measures. Public notice is evaluated where serious public impact requires it. Vendor contracts require processor notice early enough for the controller to meet this deadline.

Incident evidence follows the 24-month audit schedule or a specific legal hold. Secrets and unnecessary exposed data are not duplicated into incident tickets.

## Processors, regions, and transfer

Production stores primary customer data and backups in an approved Indonesia region by default. Every processor contract defines purpose, fields, region, security, confidentiality, subprocessors, incident timing, support access, return/deletion, audit evidence, and end-of-contract destruction.

A **cross-border transfer** is disabled until the legal/privacy owner documents the UU PDP Article 56 mechanism: equivalent/higher protection, adequate binding safeguards, or explicit subject consent only when the first two are unavailable and consent is legally appropriate. Procurement approval alone is not a transfer basis.

Processor telemetry must use redacted identifiers and never raw phone/public tokens. Staging/test use synthetic data only. Production snapshots may not be copied to developer machines.

A privacy impact assessment is mandatory before enabling specific personal data, child data, systematic large-scale monitoring, data matching, materially new technology, or another high-risk activity. A qualified privacy lead reviews every processor and deployment even when a statutory officer threshold is not triggered.

## Audit and verification

Implementation must provide automated tests and operating evidence for:

- class-to-purpose/owner/retention mapping and `retention_due_at` computation;
- terminal boundary, legal-hold inclusion/exclusion, release, retry, and idempotent deletion;
- irreversible removal from primary, read model, search index, cache, outbox, notification, support, export, and log stores;
- phone AES-256-GCM round-trip/tamper rejection, HMAC matching, masking, key separation, rotation, and authorization;
- 256-bit public token generation, digest-only storage, generic lookup failure, seven-day expiry, rotation, logging/referrer/cache protection, and rate limits;
- subject-request verification, 3 x 24 hours timers, redacted export, exception, deletion notification, and audit;
- 35-day backup expiry, quarterly isolated restore, deletion replay, and revocation replay before readiness;
- report suppression and inability to drill down below ten records;
- support just-in-time expiry and denial outside case/location scope;
- processor inventory/region checks and fail-closed cross-border transfer; and
- incident clock, required notice fields, processor escalation, and 3 x 24 hours deadline.

Privacy/security owner reviews deletion metrics monthly, sampled deletion evidence quarterly, processors and keys annually, and the whole policy at least annually or when law, purpose, schema, provider, incident, or risk changes. New versions are prospective and never weaken existing retained-data protection silently.

## Sources

- [UU PDP official text](https://jdih.komdigi.go.id/produk_hukum/view/id/832/t/undangundang+nomor+27+tahun+202) — Articles 20–24, 27–47, 51–56.
- [BPK official regulation record](https://peraturan.bpk.go.id/Details/229798/uu-no-27-tahun-2022) — status, metadata, official PDF, and constitutional-review note.
- [OWASP Cryptographic Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html) — minimization, authenticated encryption, CSPRNG, key separation, and key management.
- [OWASP Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html) — PII/token exclusion, audit purposes, access, and disposal aligned to approved retention.

The legal owner must re-check official Indonesian sources and deployment-specific sector rules before production. These sources support the controls but do not themselves prescribe Antrein's selected 90-day, 24-month, 36-month, 35-day, or other organizational periods.

## Approval

On 2026-08-02, the authorized Indonesian legal/organizational privacy owner approved `PRIVACY_POLICY_V1` exactly as proposed. The approval covers its data inventory, periods, expiry actions, masking/encryption, public capability lifecycle, data-subject workflow, legal holds, backups, support access, incidents, processors, transfer controls, and verification requirements.

Deployment-specific legal-basis, controller, processor, region, and sector-law entries remain mandatory production-readiness evidence. Any later policy change requires a new reviewed version; it must not silently extend or repurpose already collected data.