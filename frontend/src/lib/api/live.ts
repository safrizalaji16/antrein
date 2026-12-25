import { ApiError, asApiError, toApiError, type ApiResponse, type RequestOptions } from "./client";
import { EventParser, type ServerEvent } from "./sse";

/**
 * Keeps one REST resource current following ADR-0004: stream events are only
 * hints, every render comes from a REST read, and polling covers any moment the
 * stream is not healthy.
 */
export const LIVE_TIMING = {
  poll: 3_000,
  pollJitter: 0.1,
  /** Reads while the stream is healthy, for a lost hint and for values that change with time. */
  backstop: 30_000,
  /** Upper bound of the random wait before the read that follows a lost stream. */
  streamLoss: 500,
  hintDebounce: 150,
  silence: 35_000,
  reconnect: [1_000, 2_000, 4_000, 8_000, 15_000],
  reconnectJitter: 0.2,
  failureCeiling: 30_000,
  connect: 10_000,
};

export type LiveState<T> = {
  data: T | null;
  error: ApiError | null;
  /** `connected`: hints arrive. `polling`: reads succeed without hints. `stale`: the last read failed. */
  connection: "loading" | "connected" | "polling" | "stale" | "offline";
  /** Client time of the last successful read. */
  verifiedAt: number | null;
};

export type LiveOptions = {
  path: string;
  events: string | null;
  exchange: <T>(path: string, options?: RequestOptions) => Promise<ApiResponse<T>>;
};

/** Reads stop for good once the resource is gone or the caller may not see it. */
const FINAL = new Set([400, 401, 403, 404]);

export class LiveResource<T> {
  private state: LiveState<T> = { data: null, error: null, connection: "loading", verifiedAt: null };
  private readonly listeners = new Set<() => void>();
  private etag: string | null = null;
  private reading: Promise<boolean> | null = null;
  private again = false;
  private failures = 0;
  private attempts = 0;
  private cursor: string | null = null;
  private version = 0;
  private streaming = false;
  private stopped = true;
  private readTimer: ReturnType<typeof setTimeout> | undefined;
  private hintTimer: ReturnType<typeof setTimeout> | undefined;
  private streamTimer: ReturnType<typeof setTimeout> | undefined;
  private silenceTimer: ReturnType<typeof setTimeout> | undefined;
  private stream: AbortController | null = null;

  constructor(private readonly options: LiveOptions) {}

  getState = () => this.state;

  subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    if (this.listeners.size === 1) this.start();
    return () => {
      this.listeners.delete(listener);
      if (this.listeners.size === 0) this.stop();
    };
  };

  /** Reads again now, for example right after a mutation. */
  refresh = () => this.read();

  /** Shows the authoritative body a mutation just returned, then verifies it. */
  replace = (data: T) => {
    this.etag = null;
    this.update({ data, error: null });
    void this.read();
  };

  private update(change: Partial<LiveState<T>>) {
    this.state = { ...this.state, ...change };
    this.listeners.forEach((listener) => listener());
  }

  private start() {
    this.stopped = false;
    window.addEventListener("online", this.wake);
    window.addEventListener("offline", this.offline);
    window.addEventListener("focus", this.wake);
    document.addEventListener("visibilitychange", this.wake);
    void this.read();
    this.connect();
  }

  private stop() {
    this.stopped = true;
    window.removeEventListener("online", this.wake);
    window.removeEventListener("offline", this.offline);
    window.removeEventListener("focus", this.wake);
    document.removeEventListener("visibilitychange", this.wake);
    [this.readTimer, this.hintTimer, this.streamTimer, this.silenceTimer].forEach(clearTimeout);
    this.stream?.abort();
    this.stream = null;
    this.streaming = false;
  }

  private readonly wake = () => {
    if (document.visibilityState === "hidden") return;
    void this.read();
    if (!this.stream) {
      this.attempts = 0;
      this.connect();
    }
  };

  private readonly offline = () => {
    this.stream?.abort();
    clearTimeout(this.readTimer);
    this.update({ connection: "offline" });
  };

  private read(): Promise<boolean> {
    if (this.stopped) return Promise.resolve(false);
    if (this.reading) {
      this.again = true;
      return this.reading;
    }
    clearTimeout(this.readTimer);
    this.reading = this.load().finally(() => {
      this.reading = null;
      if (this.again) {
        this.again = false;
        void this.read();
      } else {
        this.schedule();
      }
    });
    return this.reading;
  }

  private async load(): Promise<boolean> {
    try {
      const response = await this.options.exchange<{ data: T }>(this.options.path, { etag: this.etag });
      if (this.stopped) return false;
      this.failures = 0;
      const fresh = response.status === 304 ? this.state.data : response.body.data;
      this.etag = response.etag;
      this.update({ data: fresh, error: null, connection: this.streaming ? "connected" : "polling", verifiedAt: Date.now() });
      return true;
    } catch (cause) {
      if (this.stopped) return false;
      this.failures += 1;
      const error = asApiError(cause);
      if (FINAL.has(error.status)) {
        this.stopped = true;
        this.stream?.abort();
        this.update({ error, connection: "stale" });
        return false;
      }
      this.update({ error, connection: navigator.onLine ? "stale" : "offline" });
      return false;
    }
  }

  private schedule(soon = false) {
    if (this.stopped || !navigator.onLine) return;
    const failed = this.failures > 0;
    const idle = this.streaming ? LIVE_TIMING.backstop : LIVE_TIMING.poll;
    const base = failed ? Math.min(LIVE_TIMING.poll * 2 ** (this.failures - 1), LIVE_TIMING.failureCeiling) : idle;
    if (soon && !failed) {
      // The server ends streams when hints are late, so this page may be behind.
      // The random wait keeps many pages from reading at the same moment.
      clearTimeout(this.readTimer);
      this.readTimer = setTimeout(() => void this.read(), Math.random() * LIVE_TIMING.streamLoss);
      return;
    }
    const wait = Math.max(base * (1 + Math.random() * LIVE_TIMING.pollJitter), (this.state.error?.retryAfter ?? 0) * 1000);
    clearTimeout(this.readTimer);
    this.readTimer = setTimeout(() => void this.read(), wait);
  }

  private reconnect(minimum = 0) {
    if (this.stopped || !this.options.events || !navigator.onLine) return;
    const steps = LIVE_TIMING.reconnect;
    const base = steps[Math.min(this.attempts, steps.length - 1)] ?? 15_000;
    this.attempts += 1;
    const spread = 1 + (Math.random() * 2 - 1) * LIVE_TIMING.reconnectJitter;
    clearTimeout(this.streamTimer);
    this.streamTimer = setTimeout(() => this.connect(), Math.max(base * spread, minimum));
  }

  private connect() {
    if (this.stopped || !this.options.events || this.stream || !navigator.onLine) return;
    clearTimeout(this.streamTimer);
    const controller = new AbortController();
    this.stream = controller;
    void this.consume(controller).then((retryAfter) => {
      clearTimeout(this.silenceTimer);
      if (this.stream === controller) this.stream = null;
      if (this.stopped) return;
      const lost = this.streaming;
      this.streaming = false;
      if (this.state.connection === "connected") this.update({ connection: "polling" });
      this.schedule(lost);
      this.reconnect(retryAfter * 1000);
    });
  }

  private keepAlive(controller: AbortController, limit: number) {
    clearTimeout(this.silenceTimer);
    this.silenceTimer = setTimeout(() => controller.abort(), limit);
  }

  /** Reads until the stream ends and resolves with the server's Retry-After seconds. */
  private async consume(controller: AbortController): Promise<number> {
    const events = this.options.events ?? "";
    const url = this.cursor ? `${events}${events.includes("?") ? "&" : "?"}lastEventId=${encodeURIComponent(this.cursor)}` : events;
    this.keepAlive(controller, LIVE_TIMING.connect);
    try {
      const response = await fetch(url, {
        headers: { Accept: "text/event-stream" },
        credentials: "same-origin",
        cache: "no-store",
        signal: controller.signal,
      });
      if (!response.ok || !response.body) {
        const failure = await toApiError(response);
        // An expired access credential is renewed by an ordinary read.
        if (failure.status === 401) void this.read();
        return failure.retryAfter ?? 0;
      }
      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      const parser = new EventParser();
      for (;;) {
        this.keepAlive(controller, LIVE_TIMING.silence);
        const { done, value } = await reader.read();
        if (done) return 0;
        for (const event of parser.push(decoder.decode(value, { stream: true }))) this.receive(event);
      }
    } catch {
      return 0;
    }
  }

  private receive(event: ServerEvent) {
    if (this.stopped) return;
    if (event.id) this.cursor = event.id;
    const version = scopeVersion(event.data);
    if (event.event === "stream.ready") {
      this.streaming = true;
      this.version = Math.max(this.version, version);
      void this.read().then((verified) => {
        if (verified) this.attempts = 0;
      });
      return;
    }
    if (event.event === "server.draining") return;
    if (event.event !== "reconcile.required") {
      if (version > 0 && version <= this.version) return;
      this.version = version;
    }
    clearTimeout(this.hintTimer);
    this.hintTimer = setTimeout(() => void this.read(), LIVE_TIMING.hintDebounce);
  }
}

function scopeVersion(data: string) {
  try {
    const parsed = JSON.parse(data) as { scopeVersion?: unknown };
    return typeof parsed.scopeVersion === "number" ? parsed.scopeVersion : 0;
  } catch {
    return 0;
  }
}
