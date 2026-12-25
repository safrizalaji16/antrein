import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { failure, json, stubFetch, type Call } from "@/src/lib/api/testing";

// Every test gets a fresh module: "last accepted" is remembered per page.
let client: typeof import("./client");

beforeEach(async () => {
  vi.resetModules();
  localStorage.clear();
  client = await import("./client");
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

/** An API whose access credential is expired until the refresh endpoint is called. */
function expiredSession(refresh: () => Response = () => json({ data: {} })) {
  let valid = false;
  return stubFetch(({ path }) => {
    if (path.endsWith("/csrf")) return json({ data: { csrfToken: "token-csrf" } });
    if (path.endsWith("/refresh")) {
      const response = refresh();
      valid = response.ok;
      return response;
    }
    return valid ? json({ data: "isi" }) : failure(401, "UNAUTHENTICATED");
  });
}
const paths = (calls: Call[]) => calls.map(({ path }) => path.replace("/api/v1/", "")).filter((path) => path !== "auth/csrf");

describe("internalExchange", () => {
  it("refreshes once and repeats a read", async () => {
    const calls = expiredSession();
    await expect(client.internalRequest("/api/v1/x")).resolves.toBe("isi");
    expect(paths(calls)).toEqual(["x", "auth/refresh", "x"]);
    expect(calls.find(({ path }) => path.endsWith("/refresh"))?.headers).toMatchObject({ "X-CSRF-Token": "token-csrf" });
  });

  // The refresh may finish in the very millisecond in which the other request started.
  it.each([
    ["within one millisecond", 0],
    ["over some time", 1],
  ])("shares one refresh between requests that fail together %s", async (_, step) => {
    let now = 1_000_000;
    vi.spyOn(Date, "now").mockImplementation(() => (now += step));
    // The browser lock serializes the two; jsdom has no Web Locks, so provide one.
    let tail: Promise<unknown> = Promise.resolve();
    vi.stubGlobal("navigator", { locks: { request: (_: string, work: () => Promise<unknown>) => (tail = tail.then(work, work)) } });
    const calls = expiredSession();
    await Promise.all([client.internalRequest("/api/v1/x"), client.internalRequest("/api/v1/y")]);
    expect(paths(calls).filter((path) => path === "auth/refresh")).toHaveLength(1);
  });

  it("repeats a mutation with its idempotency key", async () => {
    const calls = expiredSession();
    await client.internalRequest("/api/v1/x", { method: "POST", idempotencyKey: "key-1" });
    const mutations = calls.filter(({ path }) => path === "/api/v1/x");
    expect(mutations.map(({ headers }) => headers["Idempotency-Key"])).toEqual(["key-1", "key-1"]);
    expect(mutations[0]?.headers).toMatchObject({ "X-CSRF-Token": "token-csrf" });
  });

  it("verifies the session before a mutation without a key, so it is sent once", async () => {
    const calls = expiredSession();
    await client.internalRequest("/api/v1/x", { method: "PUT", body: {} });
    expect(paths(calls)).toEqual(["auth/session", "auth/refresh", "auth/session", "x"]);
  });

  it("ends the session when the refresh is refused", async () => {
    expiredSession(() => failure(401, "SESSION_REVOKED"));
    const notice = vi.fn();
    client.onSessionNotice(notice);
    await expect(client.internalRequest("/api/v1/x")).rejects.toMatchObject({ code: "SESSION_REVOKED" });
    expect(notice).toHaveBeenCalledWith("ended");
  });

  it("keeps the session when the refresh only failed to arrive", async () => {
    expiredSession(() => failure(503, "UNAVAILABLE"));
    const notice = vi.fn();
    client.onSessionNotice(notice);
    await expect(client.internalRequest("/api/v1/x")).rejects.toMatchObject({ code: "UNAVAILABLE" });
    expect(notice).not.toHaveBeenCalled();
  });

  it("does not refresh for a missing permission", async () => {
    const calls = stubFetch(() => failure(403, "FORBIDDEN"));
    await expect(client.internalRequest("/api/v1/x")).rejects.toMatchObject({ status: 403 });
    expect(calls).toHaveLength(1);
  });
});
