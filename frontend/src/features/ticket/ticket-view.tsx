"use client";

import { useEffect, useState } from "react";

import { Button, ButtonLink } from "@/src/components/button";
import { ConnectionNotice } from "@/src/components/connection";
import { ErrorNotice, Notice } from "@/src/components/notice";
import { Skeleton } from "@/src/components/states";
import { publicRequest } from "@/src/lib/api/client";
import { serverNow } from "@/src/lib/api/clock";
import { useAction, useLive, useNow } from "@/src/lib/api/hooks";
import type { Ticket } from "@/src/lib/api/types";
import { clearChallenge, onChallenge, readChallenge } from "@/src/lib/challenge";
import { formatTime } from "@/src/lib/format";
import { estimateFlagLabel } from "@/src/lib/labels";

import { useTicketAlerts } from "./alerts";
import { CancelTicket } from "./cancel-ticket";
import { summarize, terminal } from "./summary";
import { TicketSlip } from "./ticket-slip";
import { AlertPreference, KeepLink } from "./ticket-tools";

/** What stands between this ticket and its call: position, estimate, numbers in service. */
function QueueProgress({ ticket }: Readonly<{ ticket: Ticket }>) {
  if (!ticket.queue) return null;
  const { ahead, estimatedCallAt, flags, current } = ticket.queue;
  return (
    <section aria-labelledby="posisi" className="grid gap-4">
      <h2 className="text-xl font-bold" id="posisi">
        Posisi antrean
      </h2>
      <dl className="grid grid-cols-2 gap-x-6 gap-y-4 border-y-2 border-ink py-4">
        <div>
          <dt>Antrean di depan</dt>
          <dd className="font-number text-4xl font-bold">{ahead}</dd>
        </div>
        <div>
          <dt>Perkiraan dipanggil</dt>
          <dd className="font-number text-4xl font-bold">{estimatedCallAt ? formatTime(estimatedCallAt, ticket.location.timezone) : "Belum ada"}</dd>
        </div>
        <div className="col-span-2">
          <dt>Sedang dipanggil atau dilayani</dt>
          <dd>
            {current.length === 0 ? (
              <span className="font-bold">Belum ada nomor yang dipanggil</span>
            ) : (
              <ul className="flex flex-wrap gap-x-6 gap-y-1">
                {current.map((call) => (
                  <li key={call.number}>
                    <span className="font-number text-3xl font-bold">{call.number}</span> di loket {call.counterNumber}
                  </li>
                ))}
              </ul>
            )}
          </dd>
        </div>
      </dl>
      <p className="text-ink-soft">
        {flags.map((flag) => `${estimateFlagLabel[flag]} `)}
        Waktu di atas adalah perkiraan, bukan janji temu, dan dapat maju atau mundur.
      </p>
    </section>
  );
}

/** A location QR scanned with the phone's camera app lands here as one press. */
function ScannedCheckIn({ publicId, onDone }: Readonly<{ publicId: string; onDone: (ticket: Ticket) => void }>) {
  const [challenge, setChallenge] = useState<string | null>(null);
  useEffect(() => {
    const read = () => setChallenge(readChallenge());
    const timer = setTimeout(read, 0);
    const stop = onChallenge(read);
    return () => {
      clearTimeout(timer);
      stop();
    };
  }, []);
  const checkIn = useAction(
    (value: string, key) => publicRequest<Ticket>(`/api/v1/queues/${encodeURIComponent(publicId)}/check-in`, { method: "POST", body: { challenge: value }, idempotencyKey: key }),
    (ticket) => {
      clearChallenge();
      onDone(ticket);
    },
  );
  if (!challenge) {
    return (
      <ButtonLink className="w-full" href={`/q/${encodeURIComponent(publicId)}/check-in`} icon="camera" size="large">
        Check-in di lokasi
      </ButtonLink>
    );
  }
  return (
    <div className="grid gap-3">
      <Notice live tone="success">
        <p className="font-bold">QR lokasi sudah terbaca.</p>
      </Notice>
      <Button className="w-full" onClick={() => void checkIn.run(challenge)} pending={checkIn.pending} pendingLabel="Mencatat kedatangan" size="large">
        Check-in sekarang
      </Button>
      {checkIn.error && (
        <>
          <ErrorNotice error={checkIn.error} />
          <ButtonLink href={`/q/${encodeURIComponent(publicId)}/check-in`} look="secondary">
            Pindai ulang
          </ButtonLink>
        </>
      )}
    </div>
  );
}

export function TicketView({ publicId }: Readonly<{ publicId: string }>) {
  const base = `/api/v1/queues/${encodeURIComponent(publicId)}`;
  const live = useLive<Ticket>(base, `${base}/events`);
  const now = useNow(5000);
  const ticket = live.data;
  useTicketAlerts(publicId, ticket);

  const gone = live.error && [400, 404].includes(live.error.status);
  if (gone || (live.error && !ticket)) {
    return (
      <div className="grid max-w-xl gap-4">
        <h1 className="text-3xl font-bold">Tiket tidak dapat ditampilkan</h1>
        <ErrorNotice error={live.error} onRetry={gone ? undefined : () => void live.refresh()} />
        {gone && <p>Periksa kembali tautan yang Anda buka. Jika tautan lama sudah diganti petugas, gunakan tautan baru dari petugas.</p>}
        <ButtonLink className="justify-self-start" href="/" look="secondary">
          Ambil nomor baru
        </ButtonLink>
      </div>
    );
  }
  if (!ticket) return <Skeleton className="max-w-xl" label="Memuat tiket" />;

  const summary = summarize(ticket, now ?? serverNow());
  const checkInOpen = ticket.status === "BOOKED" && now !== null && now >= Date.parse(ticket.checkIn.opensAt);
  const near = ticket.status === "CHECKED_IN" && ticket.alerts.recent.some((alert) => alert.kind.startsWith("NEAR_TURN"));
  const finished = terminal.has(ticket.status);

  return (
    <div className="grid items-start gap-x-14 gap-y-8 lg:grid-cols-[minmax(0,30rem)_minmax(0,1fr)]">
      <div className="grid min-w-0 gap-5">
        <div>
          <ConnectionNotice state={live} timezone={ticket.location.timezone} />
          <TicketSlip summary={summary} ticket={ticket} />
        </div>
        <p aria-live="polite" className="sr-only" role="status">
          {summary.headline}. {summary.detail}
        </p>
        {near && (
          <Notice live tone="warning">
            <p className="font-bold">Giliran Anda semakin dekat. Bersiap di area tunggu.</p>
          </Notice>
        )}
        {checkInOpen && <ScannedCheckIn onDone={live.replace} publicId={publicId} />}
        {finished && (
          <ButtonLink className="w-full" href={`/locations/${encodeURIComponent(ticket.location.code)}/services`} size="large">
            Ambil nomor baru
          </ButtonLink>
        )}
      </div>
      <div className="grid min-w-0 max-w-xl gap-9">
        <QueueProgress ticket={ticket} />
        {!finished && (
          <section aria-labelledby="datang" className="grid gap-2">
            <h2 className="text-xl font-bold" id="datang">
              Saat datang ke lokasi
            </h2>
            {ticket.location.arrivalInstructions && <p>{ticket.location.arrivalInstructions}</p>}
            <p>
              {[ticket.location.name, ticket.location.address].filter(Boolean).join(", ")}.{ticket.location.contact && ` Kontak: ${ticket.location.contact}.`}
            </p>
            {ticket.service.requirements && (
              <p>
                <strong>Persiapan:</strong> {ticket.service.requirements}
              </p>
            )}
          </section>
        )}
        {!finished && <AlertPreference enabled={ticket.alerts.browserEnabled} onChanged={() => void live.refresh()} publicId={publicId} />}
        {!finished && <KeepLink number={ticket.queueNumber} />}
        {ticket.canCancel && <CancelTicket number={ticket.queueNumber} onCancelled={live.replace} publicId={publicId} />}
      </div>
    </div>
  );
}
