"use client";

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";

import { asApiError, exchange, newIdempotencyKey, type ApiError, type ApiResponse, type RequestOptions } from "./client";
import { serverNow } from "./clock";
import { LiveResource } from "./live";
import type { Page } from "./types";

type Exchange = <T>(path: string, options?: RequestOptions) => Promise<ApiResponse<T>>;

/** A REST resource kept current by stream hints with polling fallback. */
export function useLive<T>(path: string, events: string | null, via: Exchange = exchange) {
  const resource = useMemo(() => new LiveResource<T>({ path, events, exchange: via }), [path, events, via]);
  const state = useSyncExternalStore(resource.subscribe, resource.getState, resource.getState);
  return { ...state, refresh: resource.refresh, replace: resource.replace };
}

export type Loaded<T> = { data: T | null; error: ApiError | null; loading: boolean; reload: () => void };

/** One read per path. The previous data stays visible while the same path reloads. */
export function useLoad<T>(path: string | null, via: Exchange = exchange): Loaded<T> {
  const [revision, setRevision] = useState(0);
  const [result, setResult] = useState<{ path: string | null; revision: number; data: T | null; error: ApiError | null }>({
    path: null,
    revision: 0,
    data: null,
    error: null,
  });
  useEffect(() => {
    if (path === null) return;
    const controller = new AbortController();
    via<{ data: T }>(path, { signal: controller.signal }).then(
      ({ body }) => setResult({ path, revision, data: body.data, error: null }),
      (cause: unknown) => {
        if (!controller.signal.aborted) setResult((previous) => ({ path, revision, data: previous.path === path ? previous.data : null, error: asApiError(cause) }));
      },
    );
    return () => controller.abort();
  }, [path, revision, via]);
  const reload = useCallback(() => setRevision((value) => value + 1), []);
  const current = path !== null && result.path === path;
  return {
    data: current ? result.data : null,
    error: current && result.revision === revision ? result.error : null,
    loading: path !== null && (!current || result.revision !== revision),
    reload,
  };
}

type Pages<T> = { path: string; revision: number; rows: T[] | null; cursor: string | null; error: ApiError | null };

/** A cursor-paginated list. Changing the path or reloading starts again at the first page. */
export function usePages<T>(path: string, via: Exchange = exchange) {
  const [revision, setRevision] = useState(0);
  const [pages, setPages] = useState<Pages<T>>({ path: "", revision: 0, rows: null, cursor: null, error: null });
  const [loadingMore, setLoadingMore] = useState(false);
  const current = pages.path === path;
  useEffect(() => {
    const controller = new AbortController();
    via<Page<T>>(path, { signal: controller.signal }).then(
      ({ body }) => setPages({ path, revision, rows: body.data, cursor: body.page.nextCursor, error: null }),
      (cause: unknown) => {
        if (!controller.signal.aborted) setPages((previous) => ({ path, revision, rows: previous.path === path ? previous.rows : null, cursor: null, error: asApiError(cause) }));
      },
    );
    return () => controller.abort();
  }, [path, revision, via]);

  async function loadMore() {
    if (!current || !pages.cursor || loadingMore) return;
    setLoadingMore(true);
    try {
      const { body } = await via<Page<T>>(`${path}&cursor=${encodeURIComponent(pages.cursor)}`);
      setPages((previous) => (previous.path === path ? { ...previous, rows: [...(previous.rows ?? []), ...body.data], cursor: body.page.nextCursor, error: null } : previous));
    } catch (cause) {
      setPages((previous) => (previous.path === path ? { ...previous, error: asApiError(cause) } : previous));
    } finally {
      setLoadingMore(false);
    }
  }
  return {
    rows: current ? pages.rows : null,
    error: current ? pages.error : null,
    hasMore: current && pages.cursor !== null,
    loadMore,
    loadingMore,
    reload: useCallback(() => setRevision((value) => value + 1), []),
  };
}

export type Action<Input, Output> = {
  run: (input: Input) => Promise<Output | undefined>;
  pending: boolean;
  error: ApiError | null;
  reset: () => void;
};

/**
 * One user intent at a time. A retry of the same input after an uncertain
 * failure reuses its idempotency key; anything else is a new intent.
 */
export function useAction<Input, Output>(
  work: (input: Input, key: string) => Promise<Output>,
  onDone?: (output: Output, input: Input) => void,
): Action<Input, Output> {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const intent = useRef<{ key: string; print: string } | null>(null);
  const busy = useRef(false);
  const latest = useRef({ work, onDone });
  useEffect(() => {
    latest.current = { work, onDone };
  });

  const run = useCallback(async (input: Input) => {
    if (busy.current) return undefined;
    busy.current = true;
    const print = JSON.stringify(input) ?? "";
    if (intent.current?.print !== print) intent.current = { key: newIdempotencyKey(), print };
    setPending(true);
    setError(null);
    try {
      const output = await latest.current.work(input, intent.current.key);
      intent.current = null;
      latest.current.onDone?.(output, input);
      return output;
    } catch (cause) {
      const failure = asApiError(cause);
      if (!failure.uncertain) intent.current = null;
      setError(failure);
      return undefined;
    } finally {
      busy.current = false;
      setPending(false);
    }
  }, []);
  const reset = useCallback(() => {
    intent.current = null;
    setError(null);
  }, []);
  return { run, pending, error, reset };
}

/** Server-aligned time that re-renders every `interval`; null until hydrated. */
export function useNow(interval = 1000) {
  const [now, setNow] = useState<number | null>(null);
  useEffect(() => {
    const tick = () => setNow(serverNow());
    const first = setTimeout(tick, 0);
    const timer = setInterval(tick, interval);
    return () => {
      clearTimeout(first);
      clearInterval(timer);
    };
  }, [interval]);
  return now;
}
