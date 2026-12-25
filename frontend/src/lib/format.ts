/**
 * Every operational time is shown in the location's timezone with its
 * Indonesian abbreviation. `YYYY-MM-DD` values are local calendar dates and
 * are never shifted by a timezone.
 */
const locale = "id-ID";
const cache = new Map<string, Intl.DateTimeFormat>();

function formatter(options: Intl.DateTimeFormatOptions) {
  const key = JSON.stringify(options);
  const known = cache.get(key);
  if (known) return known;
  const created = new Intl.DateTimeFormat(locale, options);
  cache.set(key, created);
  return created;
}

function calendarDate(date: string) {
  return new Date(`${date}T00:00:00Z`);
}

/** `08.30 WIB`; without a timezone the device's own is used and not named. */
export function formatTime(iso: string, timezone?: string) {
  return formatter({ hour: "2-digit", minute: "2-digit", timeZone: timezone, timeZoneName: timezone ? "short" : undefined }).format(new Date(iso));
}

/** `08.30` for places where the timezone is already named nearby. */
export function formatClock(iso: string, timezone: string) {
  return formatter({ hour: "2-digit", minute: "2-digit", timeZone: timezone }).format(new Date(iso));
}

export function formatDateTime(iso: string, timezone?: string) {
  return formatter({ day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit", second: "2-digit", timeZone: timezone }).format(new Date(iso));
}

/** `Senin, 7 Desember 2026` */
export function formatDate(date: string) {
  return formatter({ weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "UTC" }).format(calendarDate(date));
}

/** `Sen, 7 Des` */
export function formatDateShort(date: string) {
  return formatter({ weekday: "short", day: "numeric", month: "short", timeZone: "UTC" }).format(calendarDate(date));
}

/** Today's calendar date at the location. */
export function localDate(timezone: string, now: number) {
  return new Intl.DateTimeFormat("en-CA", { year: "numeric", month: "2-digit", day: "2-digit", timeZone: timezone }).format(new Date(now));
}

export function addDays(date: string, days: number) {
  const value = calendarDate(date);
  value.setUTCDate(value.getUTCDate() + days);
  return value.toISOString().slice(0, 10);
}

/** The instant a calendar date begins at the location, for time-range queries. */
export function startOfDay(date: string, timezone: string) {
  const midnight = calendarDate(date).getTime();
  const wallClock = new Intl.DateTimeFormat("en-CA", { year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", second: "2-digit", hourCycle: "h23", timeZone: timezone });
  const offset = (instant: number) => {
    const [day, time] = wallClock.format(instant).split(", ");
    return Date.parse(`${day}T${time}Z`) - instant;
  };
  // The second pass settles dates on which the offset changes.
  return new Date(midnight - offset(midnight - offset(midnight)));
}

/** `1 jam 5 menit`, rounded to whole minutes. */
export function formatMinutes(minutes: number) {
  const whole = Math.max(0, Math.round(minutes));
  const hours = Math.floor(whole / 60);
  const rest = whole % 60;
  if (hours === 0) return `${whole} menit`;
  return rest === 0 ? `${hours} jam` : `${hours} jam ${rest} menit`;
}

export function formatDuration(seconds: number | null) {
  if (seconds === null) return "Belum ada";
  return seconds < 60 ? `${Math.round(seconds)} detik` : formatMinutes(seconds / 60);
}

/** `04:09`, for running timers. */
export function formatTimer(milliseconds: number) {
  const total = Math.max(0, Math.floor(milliseconds / 1000));
  const hours = Math.floor(total / 3600);
  const parts = [Math.floor((total % 3600) / 60), total % 60].map((part) => String(part).padStart(2, "0"));
  return hours > 0 ? `${hours}:${parts.join(":")}` : parts.join(":");
}

export function formatNumber(value: number, maximumFractionDigits = 0) {
  return new Intl.NumberFormat(locale, { maximumFractionDigits }).format(value);
}

export function formatPercent(ratio: number | null) {
  if (ratio === null) return "Belum ada";
  return new Intl.NumberFormat(locale, { style: "percent", maximumFractionDigits: 1 }).format(ratio);
}
