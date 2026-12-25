import { describe, expect, it } from "vitest";

import { addDays, formatDate, formatDateShort, formatDuration, formatMinutes, formatPercent, formatTime, formatTimer, localDate, startOfDay } from "./format";

describe("format", () => {
  it("names the timezone of the location", () => {
    expect(formatTime("2026-12-07T01:30:00Z", "Asia/Jakarta")).toBe("08.30 WIB");
    expect(formatTime("2026-12-07T01:30:00Z", "Asia/Makassar")).toBe("09.30 WITA");
    expect(formatTime("2026-12-07T01:30:00Z", "Asia/Jayapura")).toBe("10.30 WIT");
  });

  it("never shifts a calendar date", () => {
    expect(formatDate("2026-12-07")).toBe("Senin, 7 Desember 2026");
    expect(formatDateShort("2026-12-07")).toBe("Sen, 7 Des");
    expect(addDays("2026-12-31", 1)).toBe("2027-01-01");
    expect(addDays("2028-03-01", -1)).toBe("2028-02-29");
  });

  it("takes today from the location, not from UTC", () => {
    const evening = Date.parse("2026-12-07T16:30:00Z");
    expect(localDate("Asia/Jakarta", evening)).toBe("2026-12-07");
    expect(localDate("Asia/Makassar", evening)).toBe("2026-12-08");
  });

  it("finds the start of a local day, also around a clock change", () => {
    expect(startOfDay("2026-12-07", "Asia/Jakarta").toISOString()).toBe("2026-12-06T17:00:00.000Z");
    expect(startOfDay("2026-12-07", "Asia/Jayapura").toISOString()).toBe("2026-12-06T15:00:00.000Z");
    expect(startOfDay("2026-03-29", "Europe/Amsterdam").toISOString()).toBe("2026-03-28T23:00:00.000Z");
    expect(startOfDay("2026-03-30", "Europe/Amsterdam").toISOString()).toBe("2026-03-29T22:00:00.000Z");
  });

  it("writes durations in words", () => {
    expect(formatMinutes(0)).toBe("0 menit");
    expect(formatMinutes(60)).toBe("1 jam");
    expect(formatMinutes(65.4)).toBe("1 jam 5 menit");
    expect(formatDuration(null)).toBe("Belum ada");
    expect(formatDuration(42)).toBe("42 detik");
    expect(formatTimer(249_000)).toBe("04:09");
    expect(formatTimer(3_600_000 + 5_000)).toBe("1:00:05");
    expect(formatPercent(0.125)).toBe("12,5%");
  });
});
