import type { IconName } from "@/src/components/icons";
import type { Permission } from "@/src/lib/api/types";

export type Destination = { href: string; label: string; icon: IconName; anyOf: Permission[] };

export const destinations: { heading: string; items: Destination[] }[] = [
  {
    heading: "Pelayanan",
    items: [
      { href: "/staff/counter", label: "Loket saya", icon: "counter", anyOf: ["counters.operate"] },
      { href: "/staff/walk-in", label: "Daftar di tempat", icon: "plus", anyOf: ["queues.create_walkin"] },
      { href: "/staff/queues", label: "Daftar antrean", icon: "search", anyOf: ["queues.read"] },
      { href: "/staff/check-in-qr", label: "QR check-in", icon: "camera", anyOf: ["queues.check_in"] },
      { href: "/admin/operations", label: "Pantauan", icon: "screen", anyOf: ["operations.read"] },
      { href: "/admin/reports", label: "Laporan", icon: "download", anyOf: ["reports.read", "reports.read_own"] },
    ],
  },
  {
    heading: "Pengaturan",
    items: [
      { href: "/admin/locations", label: "Lokasi", icon: "pin", anyOf: ["locations.manage"] },
      { href: "/admin/services", label: "Layanan", icon: "slip", anyOf: ["services.manage"] },
      { href: "/admin/schedules", label: "Jadwal", icon: "clock", anyOf: ["schedules.manage", "schedules.override"] },
      { href: "/admin/counters", label: "Loket", icon: "counter", anyOf: ["counters.manage"] },
      { href: "/admin/users", label: "Pengguna", icon: "user", anyOf: ["users.manage"] },
      { href: "/admin/audit", label: "Catatan audit", icon: "info", anyOf: ["audit_logs.read"] },
    ],
  },
];

/** The first page a role can use. */
export function homeFor(permissions: Permission[]) {
  if (permissions.includes("operations.read")) return "/admin/operations";
  const first = destinations.flatMap((group) => group.items).find((item) => item.anyOf.some((permission) => permissions.includes(permission)));
  return first?.href ?? "/staff/queues";
}
