"use client";

import { useState } from "react";

import { Button } from "@/src/components/button";
import { TextArea } from "@/src/components/field";
import { Icon } from "@/src/components/icons";
import { ErrorNotice } from "@/src/components/notice";
import { statusLook } from "@/src/components/status";
import { useAction, useNow } from "@/src/lib/api/hooks";
import type { StaffTicket, TicketAction } from "@/src/lib/api/types";
import { internalRequest } from "@/src/lib/auth/client";
import { cx } from "@/src/lib/cx";
import { formatTimer } from "@/src/lib/format";

import { ActionDialog } from "./action-dialog";
import { actionSpecs } from "./actions";
import { TicketFacts } from "./ticket-facts";

const direct: TicketAction[] = ["serve", "recall", "complete"];

/** The ticket at this counter with the few actions its state allows. */
export function CurrentTicket({ ticket, timezone, onChanged }: Readonly<{ ticket: StaffTicket; timezone: string; onChanged: () => void }>) {
  const now = useNow();
  const [dialog, setDialog] = useState<TicketAction | null>(null);
  const [note, setNote] = useState("");
  const run = useAction(
    ({ action, body }: { action: TicketAction; body: object }, key) => internalRequest<StaffTicket>(`/api/v1/staff/queues/${ticket.id}/${action}`, { method: "POST", body, idempotencyKey: key }),
    onChanged,
  );
  const look = statusLook[ticket.status];
  const since = ticket.status === "SERVING" ? ticket.servingAt : ticket.lastCalledAt;
  const wait = ticket.calls.nextRecallAt && now !== null ? Date.parse(ticket.calls.nextRecallAt) - now : 0;
  const others = ticket.actions.filter((action) => !direct.includes(action) && action !== "rotate-token");
  const can = (action: TicketAction) => ticket.actions.includes(action);

  return (
    <section aria-labelledby="tiket-aktif" className={cx("slip", look.slip)}>
      <div className="grid gap-5 px-5 pt-5 pb-5 sm:px-8 sm:pt-7">
        <div className="flex flex-wrap items-center justify-between gap-3 text-lg font-bold">
          <p className="flex items-center gap-2">
            <Icon className="size-6" name={look.icon} />
            {look.label}
          </p>
          {since && now !== null && (
            <p className="tabular-nums" role="timer">
              {ticket.status === "SERVING" ? "Dilayani" : "Sejak panggilan"} {formatTimer(now - Date.parse(since))}
            </p>
          )}
        </div>
        <h2 className="font-number text-[clamp(5.5rem,13vw,10rem)] leading-[0.86] font-bold tracking-tight" id="tiket-aktif">
          {ticket.queueNumber}
        </h2>
        <TicketFacts ticket={ticket} timezone={timezone} />
      </div>
      <div className="slip-fold grid gap-4 px-5 pt-5 pb-8 sm:px-8">
        {can("complete") && (
          <TextArea help="Jangan menulis nama, nomor telepon, atau data pribadi lain." label="Catatan internal" maxLength={500} onChange={(event) => setNote(event.target.value)} optional rows={2} value={note} />
        )}
        <div className="grid gap-3 sm:flex sm:flex-wrap">
          {can("serve") && (
            <Button className="sm:grow" onClick={() => void run.run({ action: "serve", body: {} })} pending={run.pending} size="large">
              {actionSpecs.serve.label}
            </Button>
          )}
          {can("complete") && (
            <Button className="sm:grow" onClick={() => void run.run({ action: "complete", body: note.trim() ? { internalNote: note.trim() } : {} })} pending={run.pending} size="large">
              {actionSpecs.complete.label}
            </Button>
          )}
          {can("recall") && (
            <Button className="sm:grow" disabled={wait > 0} icon="bell" look="secondary" onClick={() => void run.run({ action: "recall", body: {} })} pending={run.pending} size="large">
              {wait > 0 ? `Panggil ulang dalam ${Math.ceil(wait / 1000)} detik` : actionSpecs.recall.label}
            </Button>
          )}
        </div>
        {ticket.status === "CALLED" && (
          <p>
            Panggilan {ticket.calls.inCycle} dari {ticket.calls.limit}
            {ticket.calls.restored && " setelah dipulihkan"}.{!can("skip") && !can("no-show") && (ticket.calls.restored ? " Tidak hadir dapat ditandai setelah panggilan kedua." : " Nomor dapat dilewati setelah tiga panggilan.")}
          </p>
        )}
        {others.length > 0 && (
          <div className="flex flex-wrap gap-2">
            {others.map((action) => (
              <Button key={action} look="secondary" onClick={() => setDialog(action)} size="small">
                {actionSpecs[action].label}
              </Button>
            ))}
          </div>
        )}
        <ErrorNotice error={run.error} />
      </div>
      {dialog && (
        <ActionDialog
          action={dialog}
          onClose={() => setDialog(null)}
          onDone={() => {
            setDialog(null);
            onChanged();
          }}
          ticket={ticket}
        />
      )}
    </section>
  );
}
