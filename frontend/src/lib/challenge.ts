/**
 * A location QR opens `/check-in#<challenge>` in whichever tab the camera app
 * picks. The short-lived challenge is handed to an open ticket tab through
 * localStorage and forgotten after five minutes, its own maximum lifetime.
 */
const KEY = "antrein.check-in.challenge";
const LIFETIME = 5 * 60_000;
const SHAPE = /^[A-Za-z0-9._~-]{16,1024}$/;

type Stored = { challenge: string; at: number };

/** Extracts the challenge from a scanned QR value: the full link or the bare code. */
export function parseChallenge(scanned: string): string | null {
  const text = scanned.trim();
  const value = text.includes("#") ? text.slice(text.indexOf("#") + 1) : text;
  return SHAPE.test(value) ? value : null;
}

export function saveChallenge(challenge: string, now = Date.now()) {
  localStorage.setItem(KEY, JSON.stringify({ challenge, at: now } satisfies Stored));
}

export function readChallenge(now = Date.now()): string | null {
  const raw = localStorage.getItem(KEY);
  if (!raw) return null;
  try {
    const stored = JSON.parse(raw) as Partial<Stored>;
    if (typeof stored.challenge === "string" && typeof stored.at === "number" && now - stored.at < LIFETIME && now >= stored.at) return stored.challenge;
  } catch {
    // Unreadable content is discarded below.
  }
  clearChallenge();
  return null;
}

export function clearChallenge() {
  localStorage.removeItem(KEY);
}

export function onChallenge(listener: () => void) {
  const handle = (event: StorageEvent) => {
    if (event.key === KEY) listener();
  };
  window.addEventListener("storage", handle);
  return () => window.removeEventListener("storage", handle);
}
