import type { TicketStatus } from "@/src/lib/api/types";
import { cx } from "@/src/lib/cx";
import { Icon, type IconName } from "./icons";

type Look = { label: string; slip: string; icon: IconName };

/** The slip colour of each status. Icon and label always carry the same meaning. */
export const statusLook: Record<TicketStatus, Look> = {
  BOOKED: { label: "Belum check-in", slip: "bg-paper", icon: "slip" },
  CHECKED_IN: { label: "Menunggu dipanggil", slip: "bg-blue", icon: "clock" },
  CALLED: { label: "Dipanggil", slip: "bg-marigold", icon: "bell" },
  SERVING: { label: "Sedang dilayani", slip: "bg-green", icon: "counter" },
  COMPLETED: { label: "Selesai", slip: "bg-grey", icon: "check" },
  SKIPPED: { label: "Dilewati", slip: "bg-pink", icon: "pause" },
  CANCELLED: { label: "Dibatalkan", slip: "bg-grey", icon: "cross" },
  NO_SHOW: { label: "Tidak hadir", slip: "bg-grey", icon: "minus" },
  EXPIRED: { label: "Kedaluwarsa", slip: "bg-grey", icon: "minus" },
};

export function StatusBadge({ status, className }: Readonly<{ status: TicketStatus; className?: string }>) {
  const look = statusLook[status];
  return (
    <span className={cx("inline-flex items-center gap-1.5 rounded-control border border-ink/50 px-2 py-0.5 text-base font-bold whitespace-nowrap", look.slip, className)}>
      <Icon className="size-4" name={look.icon} />
      {look.label}
    </span>
  );
}
