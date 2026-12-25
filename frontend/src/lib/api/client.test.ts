import { afterEach, describe, expect, it, vi } from "vitest";

import { ApiError, exchange, publicRequest } from "./client";
import { failure, json, stubFetch } from "./testing";

afterEach(() => vi.unstubAllGlobals());

async function rejection(promise: Promise<unknown>) {
  return promise.then(
    () => {
      throw new Error("expected a rejection");
    },
    (cause: unknown) => cause as ApiError,
  );
}

describe("exchange", () => {
  it("sends the idempotency key, validator and body only when given", async () => {
    const calls = stubFetch(() => json({ data: 1 }, { headers: { ETag: '"v1"' } }));
    await expect(exchange("/a")).resolves.toMatchObject({ status: 200, body: { data: 1 }, etag: '"v1"' });
    await exchange("/b", { method: "POST", body: { x: 1 }, idempotencyKey: "key-1", etag: '"v1"' });
    expect(calls[0]).toMatchObject({ method: "GET", headers: { Accept: "application/json" }, body: undefined });
    expect(calls[0]?.headers).not.toHaveProperty("Content-Type");
    expect(calls[1]).toMatchObject({ method: "POST", headers: { "Idempotency-Key": "key-1", "If-None-Match": '"v1"', "Content-Type": "application/json" }, body: { x: 1 } });
  });

  it("maps the error envelope with fields, request ID and Retry-After", async () => {
    stubFetch(() => failure(429, "RATE_LIMITED", { details: { phone: "Salah" }, headers: { "Retry-After": "12" } }));
    const error = await rejection(publicRequest("/a"));
    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({ status: 429, code: "RATE_LIMITED", message: "Pesan RATE_LIMITED", fields: { phone: "Salah" }, requestId: "req-1", retryAfter: 12, uncertain: true });
  });

  it("explains a proxy error page without leaking it", async () => {
    stubFetch(() => new Response("<html>Bad gateway</html>", { status: 502 }));
    const error = await rejection(exchange("/a"));
    expect(error).toMatchObject({ status: 502, code: "UPSTREAM_ERROR", uncertain: true });
    expect(error.message).not.toContain("html");
  });

  it("treats a lost connection as uncertain and a rejection as final", async () => {
    stubFetch(() => new TypeError("Failed to fetch"));
    expect(await rejection(exchange("/a"))).toMatchObject({ status: 0, code: "NETWORK", uncertain: true });
    stubFetch(() => failure(409, "CONFLICT"));
    expect((await rejection(exchange("/a"))).uncertain).toBe(false);
  });

  it("returns no body for 304 and 204", async () => {
    stubFetch((_, index) => new Response(null, { status: index === 0 ? 304 : 204 }));
    await expect(exchange("/a")).resolves.toMatchObject({ status: 304, body: undefined });
    await expect(publicRequest("/a")).resolves.toBeUndefined();
  });
});
