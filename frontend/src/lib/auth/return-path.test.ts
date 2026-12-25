import { describe, expect, it } from "vitest";

import { safeReturnPath } from "./return-path";

describe("safeReturnPath", () => {
  it.each(["/staff/counter", "/admin/reports", "/staff/queues?status=CALLED&date=2026-12-07"])("keeps %s", (path) => {
    expect(safeReturnPath(path)).toBe(path);
  });

  it.each([null, undefined, "", "https://contoh.test/staff", "//contoh.test", "/staff//contoh.test", "/\\contoh.test", "/q/abc", "/staff/../q/abc", "/staff/login", "/staff/login?next=/staff", "javascript:alert(1)", "/staffx"])("falls back for %s", (path) => {
    expect(safeReturnPath(path)).toBe("/staff");
  });
});
