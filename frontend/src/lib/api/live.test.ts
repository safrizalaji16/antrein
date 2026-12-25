import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { ApiError, exchange } from "./client";
import { LIVE_TIMING, LiveResource } from "./live";
import { failure, json, stubFetch } from "./testing";

type Data = { value: number };

/** A stream the test writes to by hand. */
function openStream() {
  let controller: ReadableStreamDefaultController<Uint8Array>;
  const body = new ReadableStream<Uint8Array>({
    start(created) {
      controller = created;
    },
  });
  const encoder = new TextEncoder();
  return {
    response: new Response(body, { status: 200, headers: { "Content-Type": "text/event-stream" } }),
    emit: (event: string, id: string, scopeVersion: number) => controller.enqueue(encoder.encode(`id: ${id}\nevent: ${event}\ndata: ${JSON.stringify({ scopeVersion })}\n\n`)),
    close: () => controller.close(),
  };
}

const settle = () => vi.advanceTimersByTimeAsync(0);
let stops: (() => void)[] = [];

function follow(resource: LiveResource<Data>) {
  const stop = resource.subscribe(() => undefined);
  stops.push(stop);
  return stop;
}

beforeEach(() => {
  vi.useFakeTimers();
  vi.spyOn(Math, "random").mockReturnValue(0.5);
});

afterEach(() => {
  stops.forEach((stop) => stop());
  stops = [];
  vi.useRealTimers();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe("LiveResource", () => {
  it("reads over REST and only treats newer events as hints", async () => {
    const stream = openStream();
    let value = 0;
    const calls = stubFetch(({ path }) => (path === "/q/events" ? stream.response : json({ data: { value: (value += 1) } }, { headers: { ETag: `"${value}"` } })));
    const reads = () => calls.filter(({ path }) => path === "/q").length;
    const resource = new LiveResource<Data>({ path: "/q", events: "/q/events", exchange });
    follow(resource);
    await settle();
    stream.emit("stream.ready", "10", 10);
    await settle();
    expect(resource.getState()).toMatchObject({ data: { value: 2 }, connection: "connected", error: null });

    stream.emit("queue.changed", "10", 10);
    await vi.advanceTimersByTimeAsync(LIVE_TIMING.hintDebounce + 1);
    expect(reads()).toBe(2);

    stream.emit("queue.changed", "11", 11);
    stream.emit("queue.changed", "12", 12);
    await vi.advanceTimersByTimeAsync(LIVE_TIMING.hintDebounce + 1);
    expect(reads()).toBe(3);
    expect(calls.at(-1)?.headers).toMatchObject({ "If-None-Match": '"2"' });

    // While the stream is healthy there is no polling, only a rare backstop.
    await vi.advanceTimersByTimeAsync(LIVE_TIMING.backstop * 0.9);
    expect(reads()).toBe(3);
    await vi.advanceTimersByTimeAsync(LIVE_TIMING.backstop * 0.2);
    expect(reads()).toBe(4);
  });

  it("polls without a stream and keeps the data on 304", async () => {
    const calls = stubFetch((_, index) => (index === 0 ? json({ data: { value: 1 } }, { headers: { ETag: '"a"' } }) : new Response(null, { status: 304, headers: { ETag: '"a"' } })));
    const resource = new LiveResource<Data>({ path: "/q", events: null, exchange });
    follow(resource);
    await settle();
    await vi.advanceTimersByTimeAsync(LIVE_TIMING.poll * 1.2);
    expect(calls).toHaveLength(2);
    expect(resource.getState()).toMatchObject({ data: { value: 1 }, connection: "polling" });
  });

  it("falls back to polling when the stream ends and resumes after its last event", async () => {
    const first = openStream();
    const second = openStream();
    const streams = [first, second];
    const calls = stubFetch(({ path }) => (path.startsWith("/q/events") ? (streams.shift()?.response ?? failure(503, "DRAINING")) : json({ data: { value: 1 } })));
    const resource = new LiveResource<Data>({ path: "/q", events: "/q/events", exchange });
    follow(resource);
    await settle();
    first.emit("stream.ready", "41", 3);
    await settle();
    const before = calls.filter(({ path }) => path === "/q").length;
    first.close();
    await settle();
    expect(resource.getState().connection).toBe("polling");
    await vi.advanceTimersByTimeAsync(LIVE_TIMING.streamLoss);
    expect(calls.filter(({ path }) => path === "/q").length).toBe(before + 1);
    await vi.advanceTimersByTimeAsync(1_300);
    expect(calls.map(({ path }) => path)).toContain("/q/events?lastEventId=41");
    second.emit("stream.ready", "42", 4);
    await settle();
    expect(resource.getState().connection).toBe("connected");
  });

  it("keeps the last data and marks it stale when reads fail, waiting for Retry-After", async () => {
    const calls = stubFetch((_, index) => (index === 1 ? failure(503, "UNAVAILABLE", { headers: { "Retry-After": "20" } }) : json({ data: { value: index } })));
    const resource = new LiveResource<Data>({ path: "/q", events: null, exchange });
    follow(resource);
    await settle();
    await vi.advanceTimersByTimeAsync(LIVE_TIMING.poll * 1.2);
    expect(resource.getState()).toMatchObject({ data: { value: 0 }, connection: "stale", error: { code: "UNAVAILABLE" } });
    await vi.advanceTimersByTimeAsync(19_000);
    expect(calls).toHaveLength(2);
    await vi.advanceTimersByTimeAsync(2_000);
    expect(resource.getState()).toMatchObject({ data: { value: 2 }, connection: "polling", error: null });
  });

  it("stops for good when the resource is gone", async () => {
    const calls = stubFetch(() => failure(404, "NOT_FOUND"));
    const resource = new LiveResource<Data>({ path: "/q", events: null, exchange });
    follow(resource);
    await settle();
    await vi.advanceTimersByTimeAsync(120_000);
    expect(calls).toHaveLength(1);
    expect(resource.getState().error).toBeInstanceOf(ApiError);
  });

  it("stops reading once nobody listens", async () => {
    const calls = stubFetch(() => json({ data: { value: 1 } }));
    const stop = follow(new LiveResource<Data>({ path: "/q", events: null, exchange }));
    await settle();
    stop();
    await vi.advanceTimersByTimeAsync(60_000);
    expect(calls).toHaveLength(1);
  });
});
