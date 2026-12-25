import type { DateState, EstimateFlag, HolidayKind, RecordStatus, Source } from "@/src/lib/api/types";

export const weekdays = ["Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"] as const;

/** ISO weekday (1 = Monday) to its Indonesian name. */
export function weekdayName(weekday: number) {
  return weekdays[weekday - 1] ?? "";
}

export const dateStateLabel: Record<DateState, string> = {
  OPEN: "Tersedia",
  FULL: "Kuota habis",
  REGISTRATION_CLOSED: "Pendaftaran ditutup",
  CLOSED: "Tutup",
};

export const estimateFlagLabel: Record<EstimateFlag, string> = {
  NO_ACTIVE_COUNTER: "Belum ada loket yang buka, jadi perkiraan belum tersedia.",
  MAY_EXCEED_CLOSING: "Antrean mungkin melewati jam tutup. Tanyakan kepada petugas sebelum menunggu.",
};

export const sourceLabel: Record<Source, string> = { ONLINE: "Daring", WALK_IN: "Di tempat" };
export const recordStatusLabel: Record<RecordStatus, string> = { ACTIVE: "Aktif", INACTIVE: "Nonaktif" };

export const holidayKindLabel: Record<HolidayKind, string> = {
  CLOSED: "Tutup",
  REGISTRATION_CLOSED: "Pendaftaran ditutup",
  OVERRIDE: "Jam atau kapasitas khusus",
};

/** Stable reason codes from the audit catalog. Unknown codes fall back to the code itself. */
const reasons: Record<string, string> = {
  SESSION_SECURITY_RESPONSE: "Pengamanan sesi",
  ACCOUNT_DEACTIVATED: "Akun dinonaktifkan",
  CREDENTIAL_CHANGED: "Kata sandi diganti",
  STAFF_ASSISTANCE: "Dibantu petugas",
  ACCESSIBILITY_ASSISTANCE: "Bantuan aksesibilitas",
  CUSTOMER_REQUESTED: "Dibatalkan pelanggan",
  CUSTOMER_REQUEST_CONFIRMED: "Pelanggan meminta dan sudah dikonfirmasi",
  DUPLICATE_TICKET: "Tiket ganda",
  POLICY_VIOLATION: "Melanggar ketentuan layanan",
  CUSTOMER_TEMPORARILY_UNAVAILABLE: "Pelanggan sedang tidak di tempat",
  OPERATIONAL_FLOW: "Kelancaran antrean",
  CUSTOMER_RETURNED: "Pelanggan sudah kembali",
  SUPERVISOR_APPROVED: "Disetujui Supervisor",
  CUSTOMER_ABSENT: "Pelanggan tidak ada di lokasi",
  RESTORE_WINDOW_EXPIRED: "Batas pemulihan sudah lewat",
  COUNTER_UNAVAILABLE: "Loket tidak dapat melayani",
  SERVICE_ROUTING_CORRECTION: "Salah tujuan loket",
  APPROVED_PRIORITY_ACCOMMODATION: "Akomodasi prioritas yang disetujui",
  OPERATIONAL_CORRECTION: "Koreksi operasional",
  BOOKING_WINDOW_EXPIRED: "Masa berlaku tiket habis",
  APPROVED_OPERATIONAL_REPORT: "Laporan operasional",
  APPROVED_REDRIVE: "Pengiriman ulang disetujui",
  APPROVED_CONFIGURATION_CHANGE: "Perubahan konfigurasi",
  ACCOUNT_ADMINISTRATION: "Pengelolaan akun",
  ACCESS_ADMINISTRATION: "Pengelolaan akses",
  UNANSWERED_AFTER_THREE_CALLS: "Tidak menjawab setelah tiga panggilan",
  UNANSWERED_AFTER_RESTORE: "Tidak menjawab setelah dipulihkan",
  CHECK_IN_DEADLINE_PASSED: "Melewati batas check-in",
  NO_CHECK_IN_OPPORTUNITY: "Check-in belum sempat dibuka",
  CUSTOMER_DELAY_REPORTED: "Pelanggan melapor terlambat",
  CUSTOMER_IDENTITY_VERIFIED: "Identitas pelanggan sudah diperiksa",
  USER_LOGOUT: "Pengguna keluar",
  ACCESS_CHANGED: "Akses berubah",
  PUBLIC_HOLIDAY: "Hari libur",
  STAFF_SHORTAGE: "Kekurangan petugas",
  FACILITY_ISSUE: "Gangguan fasilitas",
  OPERATIONAL_CLOSURE: "Penutupan operasional",
};

export function reasonLabel(code: string) {
  return reasons[code] ?? code;
}
