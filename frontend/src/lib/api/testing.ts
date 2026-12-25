import { vi } from "vitest";

/** Test-only helpers for the transport. Nothing outside `*.test.*` files imports this module. */
export type Call = { path: string; method: string; headers: Record<string, string>; body: unknown };

type Answer = Response | Error | Promise<Response>;

export function json(body: unknown, init: { status?: number; headers?: Record<string, string> } = {}) {
  return new Response(JSON.stringify(body), { status: init.status ?? 200, headers: { "Content-Type": "application/json", ...init.headers } });
}

export function failure(status: number, code: string, extra: { details?: Record<string, string>; headers?: Record<string, string> } = {}) {
  return json({ error: { code, message: `Pesan ${code}`, details: extra.details ?? null, requestId: "req-1" } }, { status, headers: extra.headers });
}

/** Replaces `fetch` and records every call in order. */
export function stubFetch(answer: (call: Call, index: number) => Answer) {
  const calls: Call[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn((path: string, init: RequestInit = {}) => {
      const call: Call = { path, method: init.method ?? "GET", headers: { ...(init.headers as Record<string, string>) }, body: typeof init.body === "string" ? JSON.parse(init.body) : undefined };
      calls.push(call);
      const result = answer(call, calls.length - 1);
      return result instanceof Error ? Promise.reject(result) : Promise.resolve(result);
    }),
  );
  return calls;
}
