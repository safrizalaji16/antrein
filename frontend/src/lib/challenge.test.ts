import { beforeEach, describe, expect, it } from "vitest";

import { clearChallenge, parseChallenge, readChallenge, saveChallenge } from "./challenge";

const challenge = "abcDEF123._~-abcdef";

beforeEach(() => localStorage.clear());

describe("check-in challenge", () => {
  it("reads the full link and the bare code, and refuses anything else", () => {
    expect(parseChallenge(`https://antrein.localhost/check-in#${challenge}`)).toBe(challenge);
    expect(parseChallenge(` ${challenge} `)).toBe(challenge);
    expect(parseChallenge("https://contoh.test/menu")).toBeNull();
    expect(parseChallenge("pendek")).toBeNull();
    expect(parseChallenge(`${challenge}<script>`)).toBeNull();
  });

  it("forgets it after five minutes and when the clock moved back", () => {
    saveChallenge(challenge, 1_000_000);
    expect(readChallenge(1_000_000 + 299_000)).toBe(challenge);
    expect(readChallenge(1_000_000 + 300_000)).toBeNull();
    saveChallenge(challenge, 1_000_000);
    expect(readChallenge(999_000)).toBeNull();
    expect(localStorage).toHaveLength(0);
  });

  it("discards unreadable content", () => {
    localStorage.setItem("antrein.check-in.challenge", "{");
    expect(readChallenge()).toBeNull();
    saveChallenge(challenge);
    clearChallenge();
    expect(readChallenge()).toBeNull();
  });
});
