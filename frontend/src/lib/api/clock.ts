/**
 * Countdown and deadline text follow the server clock. The `Date` response
 * header has one-second resolution, so small differences are ignored.
 */
let offset = 0;

export function syncClock(dateHeader: string | null, now = Date.now()) {
  const server = dateHeader ? Date.parse(dateHeader) : Number.NaN;
  if (Number.isNaN(server)) return;
  const difference = server - now;
  offset = Math.abs(difference) > 2000 ? difference : 0;
}

export function serverNow() {
  return Date.now() + offset;
}
