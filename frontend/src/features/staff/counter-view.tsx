"use client";

import { useEffect, useState } from "react";

import { Button, ButtonLink } from "@/src/components/button";
import { ConnectionNotice } from "@/src/components/connection";
import { Dialog } from "@/src/components/dialog";
import { ErrorNotice } from "@/src/components/notice";
import { Skeleton } from "@/src/components/states";
import { useAction, useLive, useNow } from "@/src/lib/api/hooks";
import type { StaffTicket, Workspace } from "@/src/lib/api/types";
import { internalExchange, internalRequest } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formatDuration, formatMinutes, formatTime } from "@/src/lib/format";

import { ActionDialog } from "./action-dialog";
import { OpenCounter } from "./counter-session";
import { CurrentTicket } from "./current-ticket";

function CloseCounter({ session, busy, onClosed }: Readonly<{ session: NonNullable<Workspace["session"]>; busy: boolean; onClosed: () => void }>) {
  const [open, setOpen] = useState(false);
  const close = useAction(
    () => internalRequest(`/api/v1/staff/counter-sessions/${session.id}/close`, { method: "POST" }),
    () => {
      setOpen(false);
      onClosed();
    },
  );
  return (
    <>
      <Button look="secondary" onClick={() => setOpen(true)} size="small">
        Tutup loket
      </Button>
      {open && (
        <Dialog onClose={() => setOpen(false)} title={`Tutup loket ${session.counterNumber}?`}>
          <p>{busy ? "Selesaikan atau pindahkan tiket yang sedang ditangani lebih dulu." : "Anda tidak dapat memanggil nomor sampai membuka loket lagi. Antrean yang menunggu tetap tersimpan."}</p>
          <ErrorNotice error={close.error} />
          <div className="flex flex-wrap gap-3">
            <Button disabled={busy} onClick={() => void close.run(undefined)} pending={close.pending} pendingLabel="Menutup">
              Tutup loket
            </Button>
            <Button look="secondary" onClick={() => setOpen(false)}>
              Kembali
            </Button>
          </div>
        </Dialog>
      )}
    </>
  );
}

function WaitingLine({ tickets, total }: Readonly<{ tickets: StaffTicket[]; total: number }>) {
  const now = useNow(15_000);
  if (tickets.length === 0) return <p>Belum ada pelanggan yang siap dipanggil.</p>;
  return (
    <>
      <ol className="divide-y divide-rule border-y border-rule">
        {tickets.map((ticket) => (
          <li className="flex items-baseline justify-between gap-3 py-2" key={ticket.id}>
            <span className="grid min-w-0">
              <span className="font-number text-3xl leading-none font-bold">{ticket.queueNumber}</span>
              <span className="truncate text-base">
                {ticket.customerAlias}, {ticket.serviceName}
              </span>
            </span>
            {ticket.checkedInAt && now !== null && <span className="text-base whitespace-nowrap">menunggu {formatMinutes((now - Date.parse(ticket.checkedInAt)) / 60_000)}</span>}
          </li>
        ))}
      </ol>
      {total > tickets.length && <p className="text-base text-ink-soft">Dan {total - tickets.length} nomor lain.</p>}
    </>
  );
}

function Counter({ workspace, refresh }: Readonly<{ workspace: Workspace; refresh: () => void }>) {
  const { can } = useSession();
  const { current, ready, skipped, counts, progress } = workspace;
  const [restoring, setRestoring] = useState<StaffTicket | null>(null);
  const session = workspace.session;
  const next = useAction(
    (_: null, key) => internalRequest<StaffTicket | undefined>("/api/v1/staff/queues/next", { method: "POST", body: {}, idempotencyKey: key }),
    refresh,
  );
  // Call windows close by time, not by an event, so the allowed actions are read again.
  useEffect(() => {
    if (current?.status !== "CALLED") return;
    const timer = setInterval(refresh, 15_000);
    return () => clearInterval(timer);
  }, [current?.status, refresh]);
  if (!session) return null;

  return (
    <div className="grid gap-6">
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
        <div className="flex items-center gap-4">
          <span aria-hidden="true" className="grid size-16 place-items-center rounded-control bg-ink font-number text-5xl leading-none font-bold text-white">
            {session.counterNumber}
          </span>
          <div>
            <h1 className="text-2xl font-bold sm:text-3xl">
              <span className="sr-only">Loket {session.counterNumber}, </span>
              {session.counterName}
            </h1>
            <p>{session.serviceId ? session.services.find((service) => service.id === session.serviceId)?.name : session.services.map((service) => service.name).join(", ")}</p>
          </div>
        </div>
        <CloseCounter busy={current !== null} onClosed={refresh} session={session} />
      </div>
      <div className="grid items-start gap-8 xl:grid-cols-[minmax(0,1fr)_22rem]">
        {current ? (
          <CurrentTicket key={current.id} onChanged={refresh} ticket={current} timezone={session.timezone} />
        ) : (
          <section aria-labelledby="siap" className="slip">
            <div className="grid gap-6 px-5 pt-6 pb-9 sm:px-8 sm:pt-8">
              <h2 className="text-3xl font-extrabold" id="siap">
                {counts.ready > 0 ? `${counts.ready} pelanggan siap dipanggil` : "Belum ada yang siap dipanggil"}
              </h2>
              <p className="text-lg">{counts.ready > 0 ? `Berikutnya ${ready[0]?.queueNumber ?? ""}, ${ready[0]?.serviceName ?? ""}.` : counts.booked > 0 ? `${counts.booked} orang sudah mendaftar tetapi belum check-in.` : "Nomor baru muncul di sini setelah pelanggan check-in."}</p>
              <Button className="w-full" disabled={counts.ready === 0} icon="bell" look="call" onClick={() => void next.run(null)} pending={next.pending} pendingLabel="Memanggil" size="large">
                Panggil berikutnya
              </Button>
              <ErrorNotice error={next.error} />
            </div>
          </section>
        )}
        <div className="grid gap-8">
          <section aria-labelledby="menunggu" className="grid gap-3">
            <h2 className="text-xl font-bold" id="menunggu">
              Siap dipanggil ({counts.ready})
            </h2>
            <WaitingLine tickets={ready} total={counts.ready} />
            {can("queues.create_walkin") && (
              <ButtonLink className="justify-self-start" href="/staff/walk-in" icon="plus" look="secondary" size="small">
                Daftarkan pelanggan
              </ButtonLink>
            )}
          </section>
          {skipped.length > 0 && (
            <section aria-labelledby="dilewati" className="grid gap-3">
              <h2 className="text-xl font-bold" id="dilewati">
                Dilewati
              </h2>
              <ul className="grid gap-2">
                {skipped.map((ticket) => (
                  <li className="flex flex-wrap items-center justify-between gap-3 rounded-control bg-pink px-4 py-3" key={ticket.id}>
                    <span className="grid">
                      <span className="font-number text-3xl leading-none font-bold">{ticket.queueNumber}</span>
                      {ticket.restoreUntil && <span className="text-base">Dapat dipulihkan sampai {formatTime(ticket.restoreUntil, session.timezone)}</span>}
                    </span>
                    {ticket.actions.includes("restore") && (
                      <Button disabled={current !== null} look="secondary" onClick={() => setRestoring(ticket)} size="small">
                        Panggil kembali
                      </Button>
                    )}
                  </li>
                ))}
              </ul>
              {current && <p className="text-base text-ink-soft">Selesaikan tiket yang sedang ditangani sebelum memanggil kembali.</p>}
            </section>
          )}
          <section aria-labelledby="ringkasan" className="grid gap-2">
            <h2 className="text-xl font-bold" id="ringkasan">
              Sesi ini
            </h2>
            <dl className="grid grid-cols-[1fr_auto] gap-x-4 gap-y-1">
              <dt>Dibuka</dt>
              <dd className="font-bold">{formatTime(session.openedAt, session.timezone)}</dd>
              <dt>Selesai dilayani</dt>
              <dd className="font-bold">{progress.completed}</dd>
              <dt>Rata-rata pelayanan</dt>
              <dd className="font-bold">{progress.completed > 0 ? formatDuration(progress.averageSeconds) : "Belum ada"}</dd>
            </dl>
          </section>
        </div>
      </div>
      {restoring && (
        <ActionDialog
          action="restore"
          onClose={() => setRestoring(null)}
          onDone={() => {
            setRestoring(null);
            refresh();
          }}
          ticket={restoring}
        />
      )}
    </div>
  );
}

export function CounterView() {
  const { location } = useSession();
  const live = useLive<Workspace>("/api/v1/staff/workspace", location ? `/api/v1/staff/realtime?locationId=${location.id}` : null, internalExchange);
  const { data, error, refresh } = live;
  const reload = refresh as () => void;
  if (error && !data) return <ErrorNotice error={error} onRetry={reload} />;
  if (!data) return <Skeleton label="Memuat loket" />;
  return (
    <div>
      <ConnectionNotice state={live} timezone={data.session?.timezone ?? location?.timezone} />
      {data.session ? <Counter refresh={reload} workspace={data} /> : <OpenCounter onOpened={reload} />}
    </div>
  );
}
