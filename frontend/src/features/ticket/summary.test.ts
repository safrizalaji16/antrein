import { describe, expect, it } from "vitest";

import type { Ticket, TicketStatus } from "@/src/lib/api/types";

import { summarize } from "./summary";

const at = (time: string) => `2026-12-07T${time}:00Z`;

function ticket(status: TicketStatus, change: Partial<Ticket> = {}): Ticket {
  return {
    queueNumber: "CS-023",
    bookingCode: "ABCD2345",
    status,
    statusReason: null,
    source: "ONLINE",
    visitDate: "2026-12-07",
    location: { code: "JKT", name: "Kantor Jakarta", address: "", timezone: "Asia/Jakarta" },
    service: { id: "s", name: "Layanan", requirements: "", startAt: at("01:00"), endAt: at("09:00") },
    bookedAt: at("00:30"),
    checkedInAt: null,
    servingAt: null,
    completedAt: null,
    endedAt: null,
    checkIn: { opensAt: at("02:00"), deadlineAt: at("03:15"), deadlineRevision: 0, mechanisms: ["LOCATION_QR", "STAFF_ASSISTED"] },
    queue: null,
    call: null,
    restoreUntil: null,
    canCancel: true,
    alerts: { browserEnabled: false, recent: [] },
    version: 1,
    ...change,
  } as Ticket;
}
const now = (time: string) => Date.parse(at(time));

describe("summarize", () => {
  it("tells a booked customer when to come, then that check-in is due", () => {
    expect(summarize(ticket("BOOKED"), now("01:00")).headline).toBe("Check-in dibuka pukul 09.00 WIB");
    expect(summarize(ticket("BOOKED", { visitDate: "2026-12-09" }), now("01:00")).headline).toBe("Datang Rabu, 9 Desember 2026");
    const due = summarize(ticket("BOOKED"), now("02:00"));
    expect(due).toMatchObject({ headline: "Saatnya check-in di lokasi", tone: "action" });
    expect(due.detail).toContain("10.15 WIB");
  });

  it("counts the people ahead of a customer who checked in", () => {
    const queue = { ahead: 3, estimatedCallAt: null, activeCounters: 1, flags: [], current: [] };
    expect(summarize(ticket("CHECKED_IN", { queue }), now("02:00")).headline).toBe("3 orang di depan Anda");
    expect(summarize(ticket("CHECKED_IN", { queue: { ...queue, ahead: 0 } }), now("02:00")).headline).toBe("Anda berikutnya");
  });

  it("sends a called customer to the counter", () => {
    const call = { callId: "c", callNumber: 2, counterNumber: 4, counterName: "Loket Umum", calledAt: at("02:30") };
    expect(summarize(ticket("CALLED", { call }), now("02:31"))).toEqual({ headline: "Menuju loket 4", detail: "Loket Umum, panggilan ke-2 pukul 09.30 WIB.", tone: "action" });
  });

  it("offers recovery only while a skipped ticket can be restored", () => {
    const skipped = ticket("SKIPPED", { restoreUntil: at("02:45") });
    expect(summarize(skipped, now("02:40")).detail).toContain("sebelum pukul 09.45 WIB");
    expect(summarize(skipped, now("02:45")).detail).toContain("Batas pemulihan sudah lewat");
  });

  it("separates a missed check-in from a missed call", () => {
    expect(summarize(ticket("NO_SHOW", { statusReason: "CHECK_IN_DEADLINE_PASSED" }), now("04:00")).detail).toContain("Batas check-in");
    expect(summarize(ticket("NO_SHOW", { statusReason: "CUSTOMER_ABSENT" }), now("04:00")).detail).toContain("saat dipanggil");
  });

  it("has a headline for every status", () => {
    const statuses: TicketStatus[] = ["BOOKED", "CHECKED_IN", "CALLED", "SERVING", "SKIPPED", "COMPLETED", "CANCELLED", "NO_SHOW", "EXPIRED"];
    const headlines = statuses.map((status) => summarize(ticket(status), now("02:00")).headline);
    expect(new Set(headlines).size).toBe(statuses.length);
  });
});
