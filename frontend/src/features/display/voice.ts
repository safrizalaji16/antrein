import type { DisplayCall } from "@/src/lib/api/types";

/** CHANNEL_POLICY_V1 display voice: local speech only, off by default, per device. */
const KEY = "antrein.display.voice.v1";
const LIFETIME = 365 * 24 * 3600_000;
const FRESH = 30_000;
const QUEUE_LIMIT = 5;

export type VoiceSettings = { enabled: boolean; muted: boolean; volume: number; voiceURI: string | null };
export const defaultVoice: VoiceSettings = { enabled: false, muted: false, volume: 1, voiceURI: null };

export function loadVoice(now = Date.now()): VoiceSettings {
  try {
    const stored = JSON.parse(localStorage.getItem(KEY) ?? "null") as (Partial<VoiceSettings> & { expiresAt?: number }) | null;
    if (stored && typeof stored.expiresAt === "number" && stored.expiresAt > now) {
      return {
        enabled: stored.enabled === true,
        muted: stored.muted === true,
        volume: typeof stored.volume === "number" ? Math.min(1, Math.max(0, stored.volume)) : 1,
        voiceURI: typeof stored.voiceURI === "string" ? stored.voiceURI : null,
      };
    }
  } catch {
    // Unreadable settings are discarded below.
  }
  localStorage.removeItem(KEY);
  return defaultVoice;
}

export function saveVoice(settings: VoiceSettings, now = Date.now()) {
  localStorage.setItem(KEY, JSON.stringify({ ...settings, expiresAt: now + LIFETIME }));
}

export function resetVoice() {
  localStorage.removeItem(KEY);
}

function spaced(value: string | number) {
  return String(value).replace(/[^A-Za-z0-9]/g, "").split("").join(" ");
}

export function announcement(call: Pick<DisplayCall, "number" | "counterNumber">) {
  return `Nomor antrean ${spaced(call.number)}, silakan menuju loket ${spaced(call.counterNumber)}.`;
}

export type Speech = { speak: (text: string, onEnd: () => void) => void; cancel: () => void };

/**
 * Speaks each call once, one at a time. Calls seen for the first time when they
 * are already old, such as after a reconnect, stay visual only.
 */
export class Announcer {
  private readonly seen = new Set<string>();
  private queue: DisplayCall[] = [];
  private speaking = false;

  constructor(
    private readonly speech: Speech,
    private readonly now: () => number,
  ) {}

  /** Registers what the display shows. With `silent` the calls count as already announced. */
  observe(calls: DisplayCall[], silent: boolean) {
    const called = calls.filter((call) => call.status === "CALLED");
    // A call that left the display was answered or replaced, so it is not announced late.
    this.queue = this.queue.filter((queued) => called.some((call) => call.callId === queued.callId));
    for (const call of [...called].sort((a, b) => Date.parse(a.calledAt) - Date.parse(b.calledAt))) {
      if (this.seen.has(call.callId)) continue;
      this.seen.add(call.callId);
      if (!silent && this.now() - Date.parse(call.calledAt) <= FRESH) this.queue.push(call);
    }
    this.queue = this.queue.slice(-QUEUE_LIMIT);
    this.next();
  }

  stop() {
    this.queue = [];
    this.speaking = false;
    this.speech.cancel();
  }

  private next() {
    if (this.speaking) return;
    const call = this.queue.shift();
    if (!call) return;
    if (this.now() - Date.parse(call.calledAt) > FRESH) {
      this.next();
      return;
    }
    this.speaking = true;
    this.speech.speak(announcement(call), () => {
      this.speaking = false;
      this.next();
    });
  }
}

/** `onBlocked` fires when the browser wants a press on the page before it may speak. */
export function browserSpeech(settings: () => VoiceSettings, onBlocked: () => void = () => undefined): Speech {
  let generation = 0;
  return {
    speak(text, onEnd) {
      const started = generation;
      const { voiceURI, volume } = settings();
      const utterance = new SpeechSynthesisUtterance(text);
      const voices = speechSynthesis.getVoices();
      utterance.voice = voices.find((voice) => voice.voiceURI === voiceURI) ?? voices.find(isIndonesian) ?? null;
      utterance.lang = "id-ID";
      utterance.rate = 0.9;
      utterance.volume = volume;
      const finish = () => {
        if (started === generation) onEnd();
      };
      utterance.onend = finish;
      utterance.onerror = (event) => {
        if (event.error === "not-allowed") onBlocked();
        finish();
      };
      speechSynthesis.speak(utterance);
    },
    cancel() {
      generation += 1;
      speechSynthesis.cancel();
    },
  };
}

export function isIndonesian(voice: Pick<SpeechSynthesisVoice, "lang">) {
  return /^id([-_]|$)/i.test(voice.lang);
}
