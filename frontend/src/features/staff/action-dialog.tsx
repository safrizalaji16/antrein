"use client";

import { useRef, type FormEvent } from "react";

import { Button } from "@/src/components/button";
import { Dialog } from "@/src/components/dialog";
import { focusFirstInvalid, SelectField, TextField } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { useAction, useLoad } from "@/src/lib/api/hooks";
import type { Counter, StaffTicket, TicketAction, WalkInTicket } from "@/src/lib/api/types";
import { internalExchange, internalRequest } from "@/src/lib/auth/client";
import { useFieldErrors } from "@/src/lib/form";
import { reasonLabel } from "@/src/lib/labels";

import { actionSpecs } from "./actions";

type Body = { reason?: string; minutes?: number; targetSessionId?: string };

function TargetCounter({ ticket, error }: Readonly<{ ticket: StaffTicket; error?: string }>) {
  const { data, error: failure, reload } = useLoad<Counter[]>(`/api/v1/staff/counters?locationId=${ticket.locationId}`, internalExchange);
  if (failure) return <ErrorNotice error={failure} onRetry={reload} />;
  const targets = data?.filter((counter) => counter.session && !counter.session.busy && counter.session.id !== ticket.counter?.sessionId && counter.session.serviceIds.includes(ticket.serviceId));
  if (targets?.length === 0) return <p className="font-bold">Belum ada loket lain yang dapat menerima tiket ini.</p>;
  return (
    <SelectField defaultValue="" disabled={!targets} error={error} label="Loket tujuan" name="targetSessionId">
      <option value="">{targets ? "Pilih loket" : "Memuat loket"}</option>
      {targets?.map((counter) => (
        <option key={counter.id} value={counter.session?.id}>
          Loket {counter.number}, {counter.name} ({counter.session?.officerName})
        </option>
      ))}
    </SelectField>
  );
}

/** Asks for the mandatory reason and runs one intent-specific endpoint. */
export function ActionDialog({ action, ticket, onClose, onDone }: Readonly<{ action: TicketAction; ticket: StaffTicket; onClose: () => void; onDone: (result: StaffTicket | WalkInTicket) => void }>) {
  const spec = actionSpecs[action];
  const reasons = spec.reasons?.(ticket) ?? [];
  const form = useRef<HTMLFormElement>(null);
  const run = useAction(
    (body: Body, key) => internalRequest<StaffTicket | WalkInTicket>(`/api/v1/staff/queues/${ticket.id}/${action}`, { method: "POST", body, idempotencyKey: key }),
    onDone,
  );
  const { errors, check, onInput } = useFieldErrors(run.error);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const body: Body = { reason: (data.get("reason") as string | null) ?? "" };
    const problems: Record<string, string> = {};
    if (!body.reason) problems.reason = "Pilih alasan.";
    if (action === "extend-deadline") {
      body.minutes = Number(data.get("minutes"));
      if (!Number.isInteger(body.minutes) || body.minutes < 1 || body.minutes > 30) problems.minutes = "Isi 1 sampai 30 menit.";
    }
    if (action === "reassign") {
      body.targetSessionId = (data.get("targetSessionId") as string | null) ?? "";
      if (!body.targetSessionId) problems.targetSessionId = "Pilih loket tujuan.";
    }
    if (!check(problems)) {
      focusFirstInvalid(form.current);
      return;
    }
    void run.run(body);
  }

  return (
    <Dialog onClose={onClose} title={`${spec.label}: ${ticket.queueNumber}`}>
      {spec.explain && <p>{spec.explain}</p>}
      <form className="grid gap-5" noValidate onInput={onInput} onSubmit={submit} ref={form}>
        {action === "reassign" && <TargetCounter error={errors.targetSessionId} ticket={ticket} />}
        {action === "extend-deadline" && <TextField defaultValue={15} error={errors.minutes} inputMode="numeric" label="Tambahan waktu (menit)" max={30} min={1} name="minutes" type="number" />}
        <SelectField defaultValue={reasons.length === 1 ? reasons[0] : ""} error={errors.reason} help="Alasan tersimpan di catatan audit." label="Alasan" name="reason">
          <option value="">Pilih alasan</option>
          {reasons.map((reason) => (
            <option key={reason} value={reason}>
              {reasonLabel(reason)}
            </option>
          ))}
        </SelectField>
        <ErrorNotice error={run.error} />
        <div className="flex flex-wrap gap-3">
          <Button look={spec.look === "danger" ? "danger" : "primary"} pending={run.pending} pendingLabel={spec.pending} type="submit">
            {spec.label}
          </Button>
          <Button look="secondary" onClick={onClose}>
            Kembali
          </Button>
        </div>
      </form>
    </Dialog>
  );
}
