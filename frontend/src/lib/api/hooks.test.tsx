import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "./client";
import { useAction, useLoad, usePages } from "./hooks";
import { failure, json, stubFetch } from "./testing";

afterEach(() => vi.unstubAllGlobals());

const lost = () => new ApiError({ status: 0, code: "NETWORK", message: "putus" });
const refused = () => new ApiError({ status: 409, code: "CONFLICT", message: "bentrok" });

describe("useAction", () => {
  it("reuses the key only when the same input is retried after an uncertain failure", async () => {
    const keys: string[] = [];
    const outcomes: (Error | string)[] = [lost(), "ok", lost(), "ok", refused(), "ok"];
    const work = vi.fn((_: string, key: string) => {
      keys.push(key);
      const outcome = outcomes.shift();
      return outcome instanceof Error ? Promise.reject(outcome) : Promise.resolve(outcome);
    });
    const { result } = renderHook(() => useAction(work));
    for (const input of ["a", "a", "a", "b", "b", "b"]) await act(() => result.current.run(input));
    expect(keys[1]).toBe(keys[0]);
    expect(new Set([keys[1], keys[2], keys[3], keys[4], keys[5]]).size).toBe(5);
  });

  it("ignores a second press while the first is running", async () => {
    let release: (value: string) => void = () => undefined;
    const work = vi.fn(() => new Promise<string>((resolve) => (release = resolve)));
    const done = vi.fn();
    const { result } = renderHook(() => useAction(work, done));
    act(() => void result.current.run("a"));
    act(() => void result.current.run("a"));
    expect(result.current.pending).toBe(true);
    await act(async () => {
      release("ok");
      await Promise.resolve();
    });
    expect(work).toHaveBeenCalledTimes(1);
    expect(done).toHaveBeenCalledExactlyOnceWith("ok", "a");
    expect(result.current.pending).toBe(false);
  });
});

describe("useLoad", () => {
  it("keeps the previous data visible when a reload fails", async () => {
    stubFetch((_, index) => (index === 0 ? json({ data: "isi" }) : failure(500, "INTERNAL")));
    const { result } = renderHook(() => useLoad<string>("/a"));
    await waitFor(() => expect(result.current.data).toBe("isi"));
    act(() => result.current.reload());
    await waitFor(() => expect(result.current.error?.code).toBe("INTERNAL"));
    expect(result.current.data).toBe("isi");
  });

  it("does not show the data of another path", async () => {
    stubFetch(({ path }) => (path === "/a" ? json({ data: "isi a" }) : new Promise<Response>(() => undefined)));
    const { result, rerender } = renderHook(({ path }) => useLoad<string>(path), { initialProps: { path: "/a" } });
    await waitFor(() => expect(result.current.data).toBe("isi a"));
    rerender({ path: "/b" });
    expect(result.current).toMatchObject({ data: null, loading: true });
  });
});

describe("usePages", () => {
  it("appends the next page and stops at the end", async () => {
    const calls = stubFetch(({ path }) => (path.includes("cursor=") ? json({ data: [3], page: { nextCursor: null } }) : json({ data: [1, 2], page: { nextCursor: "c/1" } })));
    const { result } = renderHook(() => usePages<number>("/a?pageSize=2"));
    await waitFor(() => expect(result.current.hasMore).toBe(true));
    await act(() => result.current.loadMore());
    expect(result.current).toMatchObject({ rows: [1, 2, 3], hasMore: false });
    expect(calls[1]?.path).toBe("/a?pageSize=2&cursor=c%2F1");
  });
});
