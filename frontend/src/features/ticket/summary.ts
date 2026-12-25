import type { Ticket } from "@/src/lib/api/types";
import { formatDate, formatTime, localDate } from "@/src/lib/format";

export type Summary = { headline: string; detail: string; tone: "waiting" | "action" | "done" };

/** The one thing a customer needs to know now, in one headline and one sentence. */
export function summarize(ticket: Ticket, now: number): Summary {
  const zone = ticket.location.timezone;
  const time = (iso: string) => formatTime(iso, zone);
  const isToday = localDate(zone, now) === ticket.visitDate;

  switch (ticket.status) {
    case "BOOKED": {
      const opens = Date.parse(ticket.checkIn.opensAt);
      if (now >= opens) {
        return { headline: "Saatnya check-in di lokasi", detail: `Check-in paling lambat pukul ${time(ticket.checkIn.deadlineAt)}. Lewat dari itu nomor Anda tidak berlaku.`, tone: "action" };
      }
      return {
        headline: isToday ? `Check-in dibuka pukul ${time(ticket.checkIn.opensAt)}` : `Datang ${formatDate(ticket.visitDate)}`,
        detail: `Check-in di lokasi antara pukul ${time(ticket.checkIn.opensAt)} dan ${time(ticket.checkIn.deadlineAt)}. Jam ini mengikuti jalannya antrean, jadi cek lagi sebelum berangkat.`,
        tone: "waiting",
      };
    }
    case "CHECKED_IN": {
      const ahead = ticket.queue?.ahead ?? 0;
      return {
        headline: ahead === 0 ? "Anda berikutnya" : `${ahead} orang di depan Anda`,
        detail: "Tetap di area tunggu. Halaman ini berubah sendiri saat nomor Anda dipanggil.",
        tone: "waiting",
      };
    }
    case "CALLED":
      return {
        headline: ticket.call ? `Menuju loket ${ticket.call.counterNumber}` : "Nomor Anda dipanggil",
        detail: ticket.call ? `${ticket.call.counterName}, panggilan ke-${ticket.call.callNumber} pukul ${time(ticket.call.calledAt)}.` : "Segera temui petugas.",
        tone: "action",
      };
    case "SERVING":
      return { headline: "Anda sedang dilayani", detail: ticket.call ? `Di loket ${ticket.call.counterNumber}, ${ticket.call.counterName}.` : "Silakan lanjutkan dengan petugas.", tone: "done" };
    case "SKIPPED":
      return {
        headline: "Nomor Anda dilewati",
        detail: ticket.restoreUntil && now < Date.parse(ticket.restoreUntil) ? `Temui petugas sebelum pukul ${time(ticket.restoreUntil)} supaya nomor Anda dapat dipanggil lagi.` : "Batas pemulihan sudah lewat. Temui petugas untuk mendaftar ulang.",
        tone: "action",
      };
    case "COMPLETED":
      return { headline: "Layanan selesai", detail: ticket.completedAt ? `Selesai pukul ${time(ticket.completedAt)}. Terima kasih sudah datang.` : "Terima kasih sudah datang.", tone: "done" };
    case "CANCELLED":
      return { headline: "Tiket dibatalkan", detail: "Nomor ini tidak akan dipanggil. Ambil nomor baru jika Anda masih membutuhkan layanan.", tone: "done" };
    case "NO_SHOW":
      return {
        headline: "Tiket tidak berlaku lagi",
        detail: ticket.statusReason === "CHECK_IN_DEADLINE_PASSED" ? "Batas check-in sudah lewat. Ambil nomor baru atau temui petugas." : "Anda tidak hadir saat dipanggil. Ambil nomor baru atau temui petugas.",
        tone: "done",
      };
    case "EXPIRED":
      return { headline: "Tiket kedaluwarsa", detail: "Antrean hari itu berakhir sebelum giliran Anda. Ambil nomor baru untuk tanggal lain.", tone: "done" };
  }
}

export const terminal = new Set(["COMPLETED", "CANCELLED", "NO_SHOW", "EXPIRED"]);
