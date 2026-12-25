import { syncClock } from "./clock";

const TIMEOUT = 15_000;
const UNREACHABLE = "Tidak dapat terhubung ke server. Periksa koneksi internet, lalu coba lagi.";

/** A failed exchange. `code` is the stable API code or a local transport code. */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields: Record<string, string>;
  readonly requestId: string | null;
  readonly retryAfter: number | null;

  constructor(init: {
    status: number;
    code: string;
    message: string;
    fields?: Record<string, string> | null;
    requestId?: string | null;
    retryAfter?: number | null;
  }) {
    super(init.message);
    this.name = "ApiError";
    this.status = init.status;
    this.code = init.code;
    this.fields = init.fields ?? {};
    this.requestId = init.requestId ?? null;
    this.retryAfter = init.retryAfter ?? null;
  }

  /** The server may or may not have applied the request, so a retry must reuse its key. */
  get uncertain() {
    return this.status === 0 || this.status === 429 || this.status >= 500;
  }
}

export function asApiError(cause: unknown): ApiError {
  if (cause instanceof ApiError) return cause;
  return new ApiError({ status: 0, code: "UNEXPECTED", message: "Terjadi kesalahan pada halaman ini. Muat ulang lalu coba lagi." });
}

export type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  idempotencyKey?: string;
  etag?: string | null;
  signal?: AbortSignal;
  headers?: Record<string, string>;
};

export type ApiResponse<T> = { status: number; body: T; etag: string | null };

function retryAfter(response: Response) {
  const seconds = Number(response.headers.get("Retry-After"));
  return Number.isFinite(seconds) && seconds > 0 ? seconds : null;
}

export async function toApiError(response: Response): Promise<ApiError> {
  type Envelope = { error?: { code?: string; message?: string; details?: Record<string, string> | null; requestId?: string } };
  let envelope: Envelope = {};
  try {
    envelope = (await response.json()) as Envelope;
  } catch {
    // A proxy answered instead of the API; the status still says enough.
  }
  return new ApiError({
    status: response.status,
    code: envelope.error?.code ?? "UPSTREAM_ERROR",
    message: envelope.error?.message ?? "Layanan sedang bermasalah. Coba lagi sebentar lagi.",
    fields: envelope.error?.details,
    requestId: envelope.error?.requestId ?? response.headers.get("X-Request-ID"),
    retryAfter: retryAfter(response),
  });
}

/** One HTTP exchange with a timeout. It never retries. */
export async function exchange<T>(path: string, options: RequestOptions = {}): Promise<ApiResponse<T>> {
  const headers: Record<string, string> = { Accept: "application/json", ...options.headers };
  if (options.body !== undefined) headers["Content-Type"] = "application/json";
  if (options.idempotencyKey) headers["Idempotency-Key"] = options.idempotencyKey;
  if (options.etag) headers["If-None-Match"] = options.etag;

  const timeout = AbortSignal.timeout(TIMEOUT);
  let response: Response;
  try {
    response = await fetch(path, {
      method: options.method ?? "GET",
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
      credentials: "same-origin",
      cache: "no-store",
      signal: options.signal ? AbortSignal.any([options.signal, timeout]) : timeout,
    });
  } catch (cause) {
    if (options.signal?.aborted) throw cause;
    throw new ApiError({ status: 0, code: timeout.aborted ? "TIMEOUT" : "NETWORK", message: UNREACHABLE });
  }
  syncClock(response.headers.get("Date"));
  const etag = response.headers.get("ETag");
  if (response.status === 304 || response.status === 204) return { status: response.status, body: undefined as T, etag };
  if (!response.ok) throw await toApiError(response);
  try {
    return { status: response.status, body: (await response.json()) as T, etag };
  } catch {
    throw new ApiError({ status: 0, code: "NETWORK", message: UNREACHABLE });
  }
}

/** Public endpoints: the ticket capability in the path is the only credential. */
export async function publicRequest<T>(path: string, options?: RequestOptions): Promise<T> {
  return (await exchange<{ data: T }>(path, options)).body?.data;
}

export function newIdempotencyKey() {
  return crypto.randomUUID();
}
