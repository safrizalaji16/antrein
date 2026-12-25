import { statusLook } from "@/src/components/status";
import { Icon } from "@/src/components/icons";
import { QrCode } from "@/src/components/qr-code";
import type { Ticket } from "@/src/lib/api/types";
import { cx } from "@/src/lib/cx";
import { formatDate } from "@/src/lib/format";

import type { Summary } from "./summary";

/** The ticket itself. Its paper colour, icon, label and headline all state the status. */
export function TicketSlip({ ticket, summary }: Readonly<{ ticket: Ticket; summary: Summary }>) {
  const look = statusLook[ticket.status];
  return (
    <section aria-label="Tiket antrean" className={cx("slip animate-print", look.slip)}>
      <div className="grid gap-5 px-5 pt-5 pb-6 sm:px-7 sm:pt-6">
        <p className="flex items-center gap-2 text-lg font-bold">
          <Icon className="size-6" name={look.icon} />
          {look.label}
        </p>
        <div>
          <p className="text-base">Nomor antrean</p>
          <h1 className={cx("font-number text-[clamp(5.5rem,30vw,9.5rem)] leading-[0.86] font-bold tracking-tight whitespace-nowrap", ticket.status === "CALLED" && "origin-left animate-call")} tabIndex={-1}>
            {ticket.queueNumber}
          </h1>
        </div>
        <div className="grid gap-1">
          <p className="text-3xl leading-tight font-extrabold">{summary.headline}</p>
          <p className="text-lg">{summary.detail}</p>
        </div>
      </div>
      <div className="slip-fold grid gap-3 px-5 pt-4 pb-6 sm:px-7">
        <dl className="grid gap-3">
          <div>
            <dt className="text-base">Layanan</dt>
            <dd className="font-bold">
              {ticket.service.name}, {ticket.location.name}
            </dd>
          </div>
          <div>
            <dt className="text-base">Tanggal kunjungan</dt>
            <dd className="font-bold">{formatDate(ticket.visitDate)}</dd>
          </div>
        </dl>
        <div className="flex items-end justify-between gap-4">
          <div>
            <p className="text-base">Kode tiket</p>
            <p className="font-number text-4xl leading-tight font-semibold tracking-wide">{ticket.bookingCode}</p>
          </div>
          <QrCode className="size-24 shrink-0 rounded-control" label={`Kode QR berisi kode tiket ${ticket.bookingCode}`} value={ticket.bookingCode} />
        </div>
      </div>
    </section>
  );
}
