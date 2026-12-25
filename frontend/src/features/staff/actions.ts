import type { StaffTicket, TicketAction } from "@/src/lib/api/types";

type Look = "primary" | "secondary" | "danger" | "quiet";

export type ActionSpec = {
  label: string;
  pending: string;
  look: Look;
  /** What the action does, shown before a reason is asked. */
  explain?: string;
  reasons?: (ticket: StaffTicket) => string[];
};

/**
 * Wording and reasons per action. Whether an action is offered at all comes
 * from `ticket.actions`, which the API computes from state, role and policy.
 */
export const actionSpecs: Record<TicketAction, ActionSpec> = {
  serve: { label: "Mulai layani", pending: "Memulai", look: "primary" },
  complete: { label: "Selesaikan layanan", pending: "Menyelesaikan", look: "primary" },
  recall: { label: "Panggil ulang", pending: "Memanggil", look: "secondary" },
  "check-in": {
    label: "Catat kedatangan",
    pending: "Mencatat",
    look: "primary",
    explain: "Pastikan pelanggan sudah berada di lokasi. Setelah dicatat, nomor ini masuk antrean panggilan.",
    reasons: () => ["STAFF_ASSISTANCE", "ACCESSIBILITY_ASSISTANCE"],
  },
  skip: {
    label: "Lewati",
    pending: "Melewati",
    look: "secondary",
    explain: "Nomor ini dapat dipulihkan satu kali dalam 15 menit jika pelanggan kembali.",
    reasons: (ticket) => [...(ticket.calls.inCycle >= ticket.calls.limit ? ["UNANSWERED_AFTER_THREE_CALLS"] : []), "CUSTOMER_TEMPORARILY_UNAVAILABLE", "OPERATIONAL_FLOW"],
  },
  restore: {
    label: "Panggil kembali",
    pending: "Memanggil",
    look: "secondary",
    explain: "Nomor langsung dipanggil ke loket Anda. Pemulihan hanya dapat dilakukan satu kali.",
    reasons: () => ["CUSTOMER_RETURNED", "SUPERVISOR_APPROVED"],
  },
  "no-show": {
    label: "Tandai tidak hadir",
    pending: "Menandai",
    look: "danger",
    explain: "Tiket ditutup dan tidak dapat dipanggil lagi.",
    reasons: (ticket) => [...(ticket.calls.inCycle >= ticket.calls.limit ? ["UNANSWERED_AFTER_RESTORE"] : []), "CUSTOMER_ABSENT"],
  },
  reassign: {
    label: "Pindahkan loket",
    pending: "Memindahkan",
    look: "secondary",
    explain: "Pilih loket yang melayani layanan ini dan sedang tidak menangani tiket.",
    reasons: () => ["COUNTER_UNAVAILABLE", "SERVICE_ROUTING_CORRECTION"],
  },
  "extend-deadline": {
    label: "Perpanjang batas check-in",
    pending: "Memperpanjang",
    look: "secondary",
    explain: "Batas check-in dapat diperpanjang satu kali, paling lama 30 menit dan tidak melewati jam tutup.",
    reasons: () => ["CUSTOMER_DELAY_REPORTED", "ACCESSIBILITY_ASSISTANCE", "OPERATIONAL_FLOW"],
  },
  "rotate-token": {
    label: "Buat tautan tiket baru",
    pending: "Membuat tautan",
    look: "secondary",
    explain: "Periksa identitas pelanggan lebih dulu. Tautan lama langsung tidak berlaku.",
    reasons: () => ["CUSTOMER_IDENTITY_VERIFIED", "SESSION_SECURITY_RESPONSE"],
  },
  cancel: {
    label: "Batalkan tiket",
    pending: "Membatalkan",
    look: "danger",
    explain: "Nomor dilepas dan tidak dapat dikembalikan.",
    reasons: () => ["CUSTOMER_REQUEST_CONFIRMED", "DUPLICATE_TICKET", "POLICY_VIOLATION"],
  },
};
