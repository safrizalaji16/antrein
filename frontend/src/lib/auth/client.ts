import { ApiError, exchange, toApiError, type ApiResponse, type RequestOptions } from "@/src/lib/api/client";

/**
 * Authenticated transport for ADR-0003 cookies. Credentials stay in cookies the
 * browser manages; this module only reads the CSRF token and decides when a
 * single refresh is worth trying.
 */
const CSRF_COOKIE = "__Host-antrein-csrf";
const REFRESHED_AT = "antrein.session.refreshed-at";
const VERIFY_AFTER = 60_000;

type SessionNotice = "ended" | "started";

const listeners = new Set<(notice: SessionNotice) => void>();
let channel: BroadcastChannel | null = null;
let lastAccepted = 0;

function openChannel() {
  if (channel || typeof BroadcastChannel === "undefined") return;
  channel = new BroadcastChannel("antrein.session");
  channel.onmessage = (event: MessageEvent<SessionNotice>) => listeners.forEach((listener) => listener(event.data));
}

/** Tells this tab and the others that the session changed. No credential is shared. */
export function announceSession(notice: SessionNotice) {
  openChannel();
  listeners.forEach((listener) => listener(notice));
  channel?.postMessage(notice);
}

export function onSessionNotice(listener: (notice: SessionNotice) => void) {
  openChannel();
  listeners.add(listener);
  return () => void listeners.delete(listener);
}

function readCookie(name: string) {
  const prefix = `${name}=`;
  const entry = document.cookie.split("; ").find((cookie) => cookie.startsWith(prefix));
  return entry ? decodeURIComponent(entry.slice(prefix.length)) : null;
}

export async function csrfToken() {
  const known = readCookie(CSRF_COOKIE);
  if (known) return known;
  const { body } = await exchange<{ data: { csrfToken: string } }>("/api/v1/auth/csrf");
  return body.data.csrfToken;
}

function refreshedAt() {
  return Number(localStorage.getItem(REFRESHED_AT) ?? 0);
}

async function withRefreshLock<T>(work: () => Promise<T>): Promise<T> {
  if (typeof navigator !== "undefined" && "locks" in navigator) {
    return navigator.locks.request("antrein.session.refresh", work);
  }
  return work();
}

/**
 * Refreshes at most once per failed request. The lock is shared by every tab:
 * presenting the same refresh token twice would revoke the whole session.
 */
async function refresh(startedAt: number) {
  await withRefreshLock(async () => {
    // Equal counts as renewed: both happened within one millisecond.
    if (refreshedAt() >= startedAt) return;
    try {
      await exchange("/api/v1/auth/refresh", { method: "POST", headers: { "X-CSRF-Token": await csrfToken() } });
    } catch (cause) {
      if (cause instanceof ApiError && (cause.status === 401 || cause.status === 403)) announceSession("ended");
      throw cause;
    }
    localStorage.setItem(REFRESHED_AT, String(Date.now()));
  });
}

async function send<T>(path: string, options: RequestOptions): Promise<ApiResponse<T>> {
  const mutation = options.method !== undefined && options.method !== "GET";
  const headers = mutation ? { ...options.headers, "X-CSRF-Token": await csrfToken() } : options.headers;
  const response = await exchange<T>(path, { ...options, headers });
  lastAccepted = Date.now();
  return response;
}

export async function internalExchange<T>(path: string, options: RequestOptions = {}): Promise<ApiResponse<T>> {
  const mutation = options.method !== undefined && options.method !== "GET";
  if (mutation && !options.idempotencyKey && Date.now() - lastAccepted > VERIFY_AFTER) {
    // A mutation without a key is never repeated, so renew an expired access
    // credential with a harmless read first.
    await internalExchange("/api/v1/auth/session");
  }
  const startedAt = Date.now();
  try {
    return await send<T>(path, options);
  } catch (cause) {
    if (!(cause instanceof ApiError) || cause.status !== 401) throw cause;
    await refresh(startedAt);
    if (mutation && !options.idempotencyKey) {
      throw new ApiError({ status: 401, code: "SESSION_RENEWED", message: "Sesi Anda baru saja diperbarui. Kirim sekali lagi." });
    }
    try {
      return await send<T>(path, options);
    } catch (second) {
      if (second instanceof ApiError && second.status === 401) announceSession("ended");
      throw second;
    }
  }
}

export async function internalRequest<T>(path: string, options?: RequestOptions): Promise<T> {
  return (await internalExchange<{ data: T }>(path, options)).body?.data;
}

/** Downloads an audited export. The access credential is renewed first, never mid-download. */
export async function downloadFile(path: string, filename: string) {
  await internalExchange("/api/v1/auth/session");
  let response: Response;
  try {
    response = await fetch(path, { credentials: "same-origin", cache: "no-store" });
  } catch {
    throw new ApiError({ status: 0, code: "NETWORK", message: "Berkas tidak dapat diunduh. Periksa koneksi, lalu coba lagi." });
  }
  if (!response.ok) throw await toApiError(response);
  const url = URL.createObjectURL(await response.blob());
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 10_000);
}
