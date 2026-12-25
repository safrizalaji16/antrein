"use client";

import { useState } from "react";

import { Button } from "@/src/components/button";
import { Dialog } from "@/src/components/dialog";
import { ErrorNotice, Notice } from "@/src/components/notice";
import { Skeleton } from "@/src/components/states";
import { StatusBadge, statusLook } from "@/src/components/status";
import { useLoad } from "@/src/lib/api/hooks";
import type { HistoryEntry, StaffTicketDetail, TicketAction } from "@/src/lib/api/types";
import { internalExchange } from "@/src/lib/auth/client";
import { formatDate, formatDateTime, formatDuration, formatTime } from "@/src/lib/format";
import { reasonLabel } from "@/src/lib/labels";

import { ActionDialog } from "./action-dialog";
import { actionSpecs } from "./actions";
import { TicketLink } from "./new-link";
import { TicketFacts } from "./ticket-facts";

/** These run only from the counter that holds the ticket. */
const counterOnly: TicketAction[] = ["serve", "recall", "complete", "restore"];

const events: Record<string, string> = {
  "queue.created": "Tiket diterbitkan",
  "queue.checked_in": "Check-in",
  "queue.called": "Dipanggil",
  "queue.recalled": "Dipanggil ulang",
  "queue.serving": "Mulai dilayani",
  "queue.completed": "Layanan selesai",
  "queue.cancelled": "Dibatalkan",
  "queue.skipped": "Dilewati",
  "queue.restored": "Dipulihkan dan dipanggil",
  "queue.no_show": "Tidak hadir",
  "queue.expired": "Kedaluwarsa",
  "queue.reassigned": "Dipindahkan loket",
  "queue.deadline_extended": "Batas check-in diperpanjang",
};

const actors: Record<HistoryEntry["actorType"], string> = { customer: "Pelanggan", user: "Petugas", system: "Sistem" };

export function TicketDetail({ id, timezone, onClose, onChanged }: Readonly<{ id: string; timezone: string; onClose: () => void; onChanged: () => void }>) {
  const { data: ticket, error, reload } = useLoad<StaffTicketDetail>(`/api/v1/staff/queues/${id}`, internalExchange);
  const [action, setAction] = useState<TicketAction | null>(null);
  const [link, setLink] = useState<string | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const actions = ticket?.actions.filter((item) => !counterOnly.includes(item)) ?? [];

  return (
    <Dialog onClose={onClose} title={ticket ? `Tiket ${ticket.queueNumber}` : "Tiket"} wide>
      {error && !ticket && <ErrorNotice error={error} onRetry={reload} />}
      {!ticket && !error && <Skeleton label="Memuat tiket" />}
      {ticket && (
        <>
          <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
            <StatusBadge status={ticket.status} />
            {ticket.statusReason && <p>{reasonLabel(ticket.statusReason)}</p>}
          </div>
          {done && (
            <Notice live tone="success">
              <p className="font-bold">{done}</p>
            </Notice>
          )}
          {link && <TicketLink number={ticket.queueNumber} publicId={link} />}
          <div className="grid gap-6 md:grid-cols-2">
            <section aria-labelledby="rincian" className="grid content-start gap-2">
              <h3 className="text-lg font-bold" id="rincian">
                Rincian
              </h3>
              <TicketFacts ticket={ticket} timezone={timezone} />
              <p>{formatDate(ticket.visitDate)}</p>
              {ticket.status === "BOOKED" && (
                <p>
                  Check-in {formatTime(ticket.checkInOpensAt, timezone)} sampai {formatTime(ticket.checkInDeadlineAt, timezone)}.
                </p>
              )}
              {ticket.counter && (
                <p>
                  Loket {ticket.counter.number}, {ticket.counter.name}.
                </p>
              )}
              {ticket.durationSeconds !== null && <p>Lama pelayanan {formatDuration(ticket.durationSeconds)}.</p>}
              {ticket.internalNote && (
                <p>
                  <strong>Catatan internal:</strong> {ticket.internalNote}
                </p>
              )}
            </section>
            <section aria-labelledby="riwayat" className="grid content-start gap-2">
              <h3 className="text-lg font-bold" id="riwayat">
                Riwayat
              </h3>
              <ol className="grid gap-3 border-l-2 border-ink pl-4">
                {ticket.history.map((entry, index) => (
                  <li key={`${entry.occurredAt}-${index}`}>
                    <p className="font-bold">
                      {events[entry.type] ?? statusLook[entry.newStatus].label}
                      {entry.counterNumber !== null && ` di loket ${entry.counterNumber}`}
                    </p>
                    <p className="text-base">
                      {formatDateTime(entry.occurredAt, timezone)}, {entry.actorName ?? actors[entry.actorType]}
                      {entry.reason && `. ${reasonLabel(entry.reason)}`}
                    </p>
                  </li>
                ))}
              </ol>
            </section>
          </div>
          {actions.length > 0 && (
            <section aria-labelledby="tindakan" className="grid gap-3 border-t border-rule pt-4">
              <h3 className="text-lg font-bold" id="tindakan">
                Tindakan
              </h3>
              <div className="flex flex-wrap gap-2">
                {actions.map((item) => (
                  <Button key={item} look={item === "check-in" ? "primary" : "secondary"} onClick={() => setAction(item)} size="small">
                    {actionSpecs[item].label}
                  </Button>
                ))}
              </div>
            </section>
          )}
          {action && (
            <ActionDialog
              action={action}
              onClose={() => setAction(null)}
              onDone={(result) => {
                setLink("publicId" in result ? result.publicId : null);
                setDone(`${actionSpecs[action].label}: berhasil.`);
                setAction(null);
                reload();
                onChanged();
              }}
              ticket={ticket}
            />
          )}
        </>
      )}
    </Dialog>
  );
}
