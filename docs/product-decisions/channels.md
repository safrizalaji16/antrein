# Antrein Launch Channels and Public-Display Capabilities

- **Status:** Approved
- **Date proposed:** 2026-08-02
- **Date approved:** 2026-08-02
- **Approved by:** Authorized product, operations, privacy, procurement, and accessibility decision-maker
- **Decision version:** `CHANNEL_POLICY_V1`
- **Related backlog task:** DOC-003
- **Decision owners:** Product, operations, privacy, procurement, and accessibility
- **Related approved decisions:** `QUEUE_POLICY_V1`, `PRIVACY_POLICY_V1`, ADR-0004

## Authority and decision boundaries

This decision resolves the optional-channel and public-display questions in PRD §11, §20, §23, Appendix A, and DESIGN §23/§42 without turning future integrations into MVP requirements.

The MoSCoW words below retain their product meaning:

- **`Must`**: required for every launch deployment.
- **`Should`**: included in pilot implementation, but degradation/unsupported hardware must not block the Must path.
- **`Could`**: intentionally excluded until a future policy version explicitly approves purpose, provider, privacy, procurement, cost, and operations.
- **`Won't`**: not implemented in MVP/pilot.

`CHANNEL_POLICY_V1` does not approve a marketing channel, background push service, paid communications vendor, customer account, or new identity-verification factor. The digital ticket remains authoritative regardless of any optional alert.

## Launch scope matrix

| Capability | MoSCoW | MVP/pilot decision | Provider/mechanism | Required fallback |
|---|---|---|---|---|
| Digital ticket and in-page status | `Must` | Approved and mandatory | Antrein REST/SSE with ADR-0004 reconciliation | REST refetch and three-second polling when SSE is unavailable. |
| Visual public display | `Must` | Approved and mandatory | Antrein display route; queue/counter data only | Last-known state visibly marked stale plus polling/reconnect; manual staff procedure during outage. |
| On-site rotating QR check-in | `Should` | Approved for pilot and operationally required by `QUEUE_POLICY_V1` | Antrein-generated rotating signed on-site QR | Approved staff-assisted fallback at the location. |
| Local browser notification | `Should` | Approved for pilot, opt-in, and nonessential | Browser Notifications API; local page/service-worker display only | In-page status, ticket-page alerts, and REST/SSE remain complete when unsupported or denied. |
| Public-display voice | `Should` | Approved as a location/device feature, default OFF | Browser/OS SpeechSynthesis only | Visual display remains authoritative; staff calls remain operational. |
| Customer OTP recovery | `Could` | Not approved for MVP/pilot | No provider | Support-assisted recovery under verified privacy/support procedure. |
| WhatsApp messages | `Could` | Not approved for MVP/pilot | No provider | Digital ticket and local browser notification. |
| SMS messages | `Could` | Not approved for MVP/pilot | No provider | Digital ticket and local browser notification. |
| Email messages | `Could` | Not approved for MVP/pilot | No provider | Digital ticket and local browser notification. |
| Kiosk/printed ticket | `Won't` | Excluded from MVP/pilot | None | Staff creates a walk-in entry and communicates the queue number verbally/visually. |

Background Web Push, customer recovery OTP, external messaging, physical speakers supplied by the product, kiosks, and printers require a future policy version. An implementation may retain adapter interfaces but must not ship dormant vendor SDKs, credentials, consent UI, or costs for excluded channels.

## In-page and digital-ticket behavior

The customer ticket page is the only customer channel required to represent authoritative queue state. It:

- receives notification hints through REST/SSE and reconciles authoritative state through REST;
- displays changes for near-turn, `called`, `skipped`, `cancelled`, and `completed` events;
- remains fully usable when notification permission is `default`, `granted`, or `denied`;
- provides visible status, text explanation, and next action rather than relying on color, sound, or an OS notification;
- does not mutate queue state based on notification delivery/acknowledgement; and
- treats provider/browser failure as notification failure only, never as booking/call/check-in failure.

If the page is visible, update the in-page alert and accessible live region instead of creating a duplicate OS notification. If the page is hidden but remains open, the approved local browser mechanism may display the generic system notification. Closing the page/browser ends local alert delivery; this limitation must be disclosed before opt-in.

## Browser notification mechanism

Pilot browser notifications use the **Notifications API** in a secure HTTPS context. Permission is requested only after the customer selects a clearly labeled Indonesian opt-in control on the digital-ticket page—an **explicit user gesture**. The app preference is **default OFF** for every ticket.

The implementation rules are:

1. Explain that alerts are optional, require the ticket page to remain open, may not work on every device, and never replace the digital ticket.
2. Record the ticket-level app preference separately from browser permission. Browser permission is not treated as marketing consent.
3. Request permission once after positive intent. If the state is `denied`, do not reprompt; show unobtrusive instructions for browser settings only when the customer asks to enable it again.
4. On desktop, use `Notification` where supported. On mobile-capable browsers, use a same-origin service worker and `ServiceWorkerRegistration.showNotification()` because the constructor is not reliable on most mobile browsers.
5. Use the Page Visibility API: visible page means in-page alert only; hidden-but-open page may receive one local system notification.
6. Use a stable event/template tag so duplicate/replayed hints replace or suppress the same alert.
7. Notification click focuses the existing matching ticket client. The notification and service worker do not store or embed a customer name, phone, queue number, location/service name, internal ID, or **public token**.
8. Generic title/body examples are `Antrein` / `Giliran Anda semakin dekat. Buka tiket digital.` and `Antrein` / `Status antrean Anda berubah. Buka tiket digital.`
9. A browser acceptance acknowledgement means only that the API accepted display; it never proves the customer saw or acted on the alert.
10. Revocation, terminal status, expiry, or ticket preference OFF prevents future intents according to `PRIVACY_POLICY_V1` retention.

There is **no Push API**, **no Web Push subscription**, **no VAPID key**, and no commercial push aggregator at MVP/pilot launch. The page must be open in the browser process for an event to trigger the local mechanism. Background delivery when the app is closed is Post-MVP because Push API subscription endpoints are bearer-capability URLs routed through browser-vendor push services and need separate privacy, processor, transfer, security, procurement, and support approval.

## Notification events and thresholds

The approved near-turn thresholds are **five and two tickets ahead**. They are snapshot values in `CHANNEL_POLICY_V1`, not arbitrary per-request numbers.

- Near-turn eligibility applies only to `CHECKED_IN` tickets.
- Each ticket/policy/channel/template has one dedupe record per crossed threshold.
- If one recalculation jumps across both thresholds, emit the **most urgent crossed threshold only** (`two`) and record both as crossed so `five` is not sent later.
- Reordering, restore, replay, refresh, or reconnect cannot re-emit a crossed threshold for the same policy version.
- A notification hint older than 30 seconds on first client observation updates in-page state but does not create a stale OS notification.
- No near-turn alert is produced after cancellation, skip, service start, completion, no-show, or expiry.

Eligible status alert types are `called`, `skipped`, `cancelled`, and `completed`. Every unique domain event creates at most one intent per approved channel/template version. Recall is a new call event and may create a new `called` alert only when it passes call-policy and freshness checks. Delivery attempts use bounded timeout/retry and redacted errors; they do not hold a queue transaction open.

There are no marketing reminders, daily summaries, quiet-hour overrides, or engagement notifications. The immediate queue lifecycle is the sole purpose.

## OTP recovery decision

**OTP recovery is not approved for MVP**. There is no SMS, WhatsApp, email, or OTP provider; no OTP secret/template; no credential; and no recurring cost authorization.

The public ticket capability defined by `PRIVACY_POLICY_V1` remains the normal access mechanism. A customer who loses it uses **support-assisted recovery**: authorized staff verify through the approved manual callback/in-person procedure, record the case and reason, rotate the old public capability immediately, and deliver the replacement only through the verified interaction. Queue number or phone suffix alone is not sufficient.

A future OTP proposal must define provider/region/processor role, channel ownership, consent/legal basis, destination verification, abuse/rate limits, TTL, attempt cap, replay prevention, account enumeration protection, template, accessibility, support, cost ceiling, outage behavior, and retention before implementation begins.

## QR check-in relationship

DOC-003 does not reopen the check-in proof selected by `QUEUE_POLICY_V1`:

- on-site proof uses a **rotating signed on-site QR** generated by Antrein;
- each displayed proof is valid for at most **five minutes**;
- static location codes and remote check-in are disabled;
- a scoped **staff-assisted fallback** is available and audited; and
- check-in eligibility/window remains entirely controlled by the ticket's queue-policy snapshot.

No third-party QR provider is required. QR signing material is an application secret stored/rotated through the approved secret-management deployment decision, never shipped to the browser. The QR contains no customer PII or customer public ticket capability.

## Public-display voice policy

Voice is approved as an optional Should-have using browser/OS **SpeechSynthesis**. It is **default OFF per display device** and must be enabled by an operator gesture after confirming the correct audio output. No cloud text-to-speech SDK or paid provider is added.

Behavior:

- Indonesian language tag **`id-ID`**; choose an available Indonesian voice, otherwise the device default with an operator warning.
- Speak queue number and counter number only—**no customer PII**, service details, phone, ticket/public token, notes, or internal ID.
- Template: `Nomor antrean {digit-spaced queue number}, silakan menuju loket {digit-spaced counter number}.`
- Make **one announcement per unique `call_id`**. A recall has its own call ID and is announced once; the queue policy's three-call/60-second controls remain authoritative.
- Announce only a newly observed call whose authoritative occurrence is no more than **30 seconds** old. Reconnect/replay older than that updates the visual display without speech, preventing a burst.
- Queue utterances serially; cap the queue, discard obsolete superseded calls, and call `speechSynthesis.cancel()` on mute, location change, display disablement, or operator reset.
- Provide persistent **mute**, stop, test-voice, voice choice, and **volume** controls. Audio is never the sole indication.
- Persist only `{enabled, muted, volume, voiceURI, expiresAt}` under `antrein.display.voice.v1`; no location, user, ticket, or device identifier. Device settings expire after **365 days** without change and clear on operator reset or policy-version change.
- Unsupported/missing voice/audio-output behavior displays a visible warning but never blocks the visual display or staff workflow.

The implementation must satisfy WCAG audio-control intent even when an utterance is brief: an obvious independent mute/stop and volume control is always available. Operations must test the actual screen, browser, OS voice, amplifier/speaker, ambient audibility, pronunciation, and device wake/restart behavior before enabling a location. Antrein does not require procurement of physical speakers for MVP.

## External channel decision

**WhatsApp, SMS, and email are not approved for MVP/pilot.** They remain Phase 2/Post-MVP options. Therefore:

- no provider or processor is selected;
- no templates, sender/domain/number, API keys, webhooks, SDKs, destination fields, or opt-in checkboxes are created;
- no delivery SLA or customer expectation is presented;
- no recurring or per-message budget is authorized; and
- NOTIFY-010 remains intentionally blocked until a future approved provider decision exists.

A future decision must record provider, Indonesia/cross-border processing, contract and subprocessor review, explicit channel preference/consent where applicable, template approval, destination lifecycle, unsubscribe, credential rotation, webhook verification, retries, cost ceiling/alerts, retention, incident escalation, fallback, and pilot exit criteria.

## Provider, credential, consent, and cost matrix

| Approved capability | Provider/processor | Credentials/secrets | Consent/preference | Approved cost | Failure behavior |
|---|---|---|---|---|---|
| REST/SSE digital ticket | Antrein deployment only | Normal TLS/application deployment secrets; no channel credentials | Core service processing; no optional-channel opt-in | Existing hosting budget | REST reconciliation and polling; show stale/offline state. |
| Local browser notification | Browser/OS Notifications API; no paid provider | **no channel credentials**, no VAPID | Browser permission plus per-ticket preference, default OFF | **zero incremental provider fee** | In-page ticket remains complete when unsupported or denied; no retry that affects queue state. |
| Rotating on-site QR | Antrein deployment only | Dedicated signing key in secret manager | No optional notification consent; on-site customer action | Existing infrastructure budget | staff-assisted fallback; reject expired/invalid QR. |
| Public-display voice | Browser/OS SpeechSynthesis; **no paid provider** | None | Location/operator enablement; not customer marketing consent | zero incremental provider fee; existing device/audio hardware only | Visual display remains authoritative; visible warning and manual staff call. |

No external messaging capability has an approved provider, credential, consent flow, or budget under this version.

## Privacy, accessibility, and fallback

All channels obey `PRIVACY_POLICY_V1` and purpose limitation:

- notification/voice payloads contain **no customer PII** and no customer public capability;
- public display exposes queue/counter information only;
- permission/preference, intent, attempt, and error retention follow the approved Notification and Audit classes;
- service-worker cache and browser storage never retain the raw ticket capability for notification delivery;
- no event or delivery status is used for profiling, analytics identity, advertising, or queue priority;
- unsupported or denied browser capability is a normal state, not an error or degraded customer right;
- every sound/system notification has equivalent visible text/state;
- in-page status uses accessible live-region behavior without repeated/coercive announcements; and
- visual display remains authoritative when voice is muted, stale, unsupported, or disabled.

Fallback hierarchy:

1. Authoritative digital ticket with REST reconciliation.
2. In-page alert while the ticket page is open.
3. Optional local OS notification when permission is granted and the page is hidden but alive.
4. Visual public display for on-site calls.
5. Optional local voice supplement.
6. Staff operational/manual communication during device/network failure.

External channel failure can never cancel, roll back, reprioritize, skip, or complete a ticket.

## Verification matrix

Implementation evidence must include:

- REST/SSE and polling behavior with notifications fully disabled;
- browser `default`/`granted`/`denied`/unsupported states, explicit-gesture prompt, no reprompt after denial, and per-ticket opt-out;
- visible-versus-hidden Page Visibility behavior and mobile service-worker `showNotification()` fallback;
- generic title/body, no PII/token/queue/location/service leakage, click focuses the existing ticket page, and no Push API/VAPID/subscription request;
- five/two threshold boundaries, a jump across both, dedupe, stale replay, restore, call/recall, and terminal-state exclusion;
- browser close/reopen disclosure and proof that no background delivery is claimed;
- rotating/expired/tampered QR and audited staff fallback;
- SpeechSynthesis unsupported/no-voice, operator activation, `id-ID`, digit pronunciation, unique-call dedupe, recall, 30-second freshness, reconnect replay, queue cap, mute/stop/volume, 365-day expiry, device reset, and visual fallback;
- test fixtures containing realistic PII to prove notification, voice, display, logs, metrics, and errors exclude it;
- provider/credential/SDK scans proving WhatsApp/SMS/email/OTP/Web Push are absent; and
- product, operations, privacy, procurement, and accessibility UAT on representative desktop/mobile and public-display devices.

A Should-have may be disabled for a specific unsupported device during pilot only when the fallback is tested and the limitation is recorded. This does not authorize removing Must-have ticket/display behavior.

## Sources

- [MDN — Using the Notifications API](https://developer.mozilla.org/en-US/docs/Web/API/Notifications_API/Using_the_Notifications_API) — explicit permission, HTTPS, mobile service-worker guidance, tags, and lifecycle.
- [MDN — Notification constructor](https://developer.mozilla.org/en-US/docs/Web/API/Notification/Notification) — mobile constructor limitation and `showNotification()` alternative.
- [MDN — ServiceWorkerRegistration.showNotification()](https://developer.mozilla.org/en-US/docs/Web/API/ServiceWorkerRegistration/showNotification) — local/persistent notification display API.
- [MDN — Page Visibility API](https://developer.mozilla.org/en-US/docs/Web/API/Page_Visibility_API) — reliable visible/hidden page state.
- [MDN — Push API](https://developer.mozilla.org/en-US/docs/Web/API/Push_API) — background behavior and sensitive capability subscription endpoints; used to define what this MVP explicitly excludes.
- [MDN — SpeechSynthesis](https://developer.mozilla.org/en-US/docs/Web/API/SpeechSynthesis) — local synthesis controller, voices, speak/cancel behavior, and compatibility.
- [MDN — SpeechSynthesisUtterance](https://developer.mozilla.org/en-US/docs/Web/API/SpeechSynthesisUtterance) — language, voice, rate, pitch, and volume controls.
- [W3C WAI — WCAG 2.2 Audio Control](https://www.w3.org/WAI/WCAG22/Understanding/audio-control.html) — pause/stop or independent volume control for automatically played audio.

Browser/device support must still be tested against the supported-browser matrix at implementation time. Source capability documentation does not guarantee a particular installed Indonesian voice or OS notification policy.

## Approval

On 2026-08-02, the authorized product, operations, privacy, procurement, and accessibility decision-maker approved `CHANNEL_POLICY_V1` exactly as proposed. No provider, budget, OTP, Web Push, WhatsApp, SMS, or email capability is implied beyond the matrix.

Any expansion requires a future reviewed policy version with the missing provider, privacy, procurement, consent, credential, cost, support, retention, fallback, and test decisions.