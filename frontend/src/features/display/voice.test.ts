import { beforeEach, describe, expect, it, vi } from "vitest";

import type { DisplayCall } from "@/src/lib/api/types";

import { Announcer, announcement, defaultVoice, isIndonesian, loadVoice, saveVoice } from "./voice";

const start = Date.parse("2026-12-07T02:00:00Z");

function call(id: string, secondsAgo = 0, change: Partial<DisplayCall> = {}): DisplayCall {
  return { callId: id, number: `CS-0${id}`, counterNumber: 3, counterName: "Loket", status: "CALLED", callNumber: 1, calledAt: new Date(start - secondsAgo * 1000).toISOString(), ...change };
}

function setup() {
  let now = start;
  const spoken: string[] = [];
  const endings: (() => void)[] = [];
  const cancel = vi.fn();
  const announcer = new Announcer({ speak: (text, onEnd) => void (spoken.push(text), endings.push(onEnd)), cancel }, () => now);
  return { announcer, spoken, cancel, finish: () => endings.shift()?.(), wait: (seconds: number) => (now += seconds * 1000) };
}

describe("announcement", () => {
  it("spells the number and names only the counter", () => {
    expect(announcement({ number: "CS-023", counterNumber: 12 })).toBe("Nomor antrean C S 0 2 3, silakan menuju loket 1 2.");
  });
});

describe("Announcer", () => {
  it("speaks each call once, one after another, oldest first", () => {
    const { announcer, spoken, finish } = setup();
    announcer.observe([call("12", 1), call("11", 5)], false);
    announcer.observe([call("12", 1), call("11", 5)], false);
    expect(spoken).toHaveLength(1);
    expect(spoken[0]).toContain("0 1 1");
    finish();
    finish();
    expect(spoken).toHaveLength(2);
    expect(spoken[1]).toContain("0 1 2");
  });

  it("speaks again for a recall, which has its own call ID", () => {
    const { announcer, spoken, finish } = setup();
    announcer.observe([call("11")], false);
    finish();
    announcer.observe([call("99", 0, { number: "CS-011" })], false);
    expect(spoken).toHaveLength(2);
  });

  it("stays silent for old calls and for what was on screen when it was switched on", () => {
    const { announcer, spoken } = setup();
    announcer.observe([call("11", 31)], false);
    announcer.observe([call("12")], true);
    announcer.observe([call("12")], false);
    announcer.observe([call("13", 0, { status: "SERVING" })], false);
    expect(spoken).toEqual([]);
  });

  it("drops a waiting call that left the screen or grew old", () => {
    const { announcer, spoken, finish, wait } = setup();
    announcer.observe([call("11", 3), call("12", 2), call("13", 1)], false);
    announcer.observe([call("11", 3), call("13", 1)], false);
    wait(40);
    finish();
    expect(spoken).toHaveLength(1);
  });

  it("stops at once", () => {
    const { announcer, cancel, spoken } = setup();
    announcer.observe([call("11", 2), call("12", 1)], false);
    announcer.stop();
    expect(cancel).toHaveBeenCalledOnce();
    expect(spoken).toHaveLength(1);
  });
});

describe("voice settings", () => {
  beforeEach(() => localStorage.clear());

  it("is off until someone turns it on, and expires after a year", () => {
    expect(loadVoice(start)).toEqual(defaultVoice);
    expect(defaultVoice.enabled).toBe(false);
    saveVoice({ enabled: true, muted: false, volume: 0.5, voiceURI: "id" }, start);
    expect(loadVoice(start + 364 * 86_400_000)).toEqual({ enabled: true, muted: false, volume: 0.5, voiceURI: "id" });
    expect(loadVoice(start + 366 * 86_400_000)).toEqual(defaultVoice);
  });

  it("ignores damaged settings", () => {
    localStorage.setItem("antrein.display.voice.v1", '{"enabled":"yes","volume":9,"expiresAt":9999999999999}');
    expect(loadVoice(start)).toEqual({ ...defaultVoice, volume: 1 });
    localStorage.setItem("antrein.display.voice.v1", "{");
    expect(loadVoice(start)).toEqual(defaultVoice);
  });

  it("recognizes Indonesian voices", () => {
    expect(["id-ID", "id_ID", "id"].every((lang) => isIndonesian({ lang }))).toBe(true);
    expect(["en-ID", "idx"].some((lang) => isIndonesian({ lang }))).toBe(false);
  });
});
