"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";

import { ButtonLink } from "@/src/components/button";
import { ErrorNotice, Notice } from "@/src/components/notice";
import { Skeleton } from "@/src/components/states";
import { StatusBadge } from "@/src/components/status";
import { publicRequest } from "@/src/lib/api/client";
import { useAction, useLive, useNow } from "@/src/lib/api/hooks";
import type { Ticket } from "@/src/lib/api/types";
import { clearChallenge, parseChallenge } from "@/src/lib/challenge";
import { formatTime } from "@/src/lib/format";

import { Scanner } from "./scanner";

export function TicketCheckIn({ publicId }: Readonly<{ publicId: string }>) {
  const router = useRouter();
  const base = `/api/v1/queues/${encodeURIComponent(publicId)}`;
  const { data: ticket, error, refresh } = useLive<Ticket>(base, `${base}/events`);
  const now = useNow();
  const [rejected, setRejected] = useState<string | null>(null);
  const [unreadable, setUnreadable] = useState(false);
  const checkIn = useAction(
    (challenge: string, key) => publicRequest<Ticket>(`${base}/check-in`, { method: "POST", body: { challenge }, idempotencyKey: key }),
    () => {
      clearChallenge();
      router.replace(`/q/${encodeURIComponent(publicId)}`);
    },
  );

  function scan(value: string) {
    if (checkIn.pending || value === rejected) return;
    const challenge = parseChallenge(value);
    setUnreadable(!challenge);
    setRejected(value);
    if (challenge) void checkIn.run(challenge);
  }

  const back = (
    <ButtonLink className="-ml-3 justify-self-start" href={`/q/${encodeURIComponent(publicId)}`} icon="back" look="quiet" size="small">
      Kembali ke tiket
    </ButtonLink>
  );
  if (error && !ticket) {
    return (
      <div className="grid max-w-xl gap-4">
        {back}
        <h1 className="text-3xl font-bold">Check-in tidak dapat dibuka</h1>
        <ErrorNotice error={error} onRetry={error.status === 404 ? undefined : () => void refresh()} />
      </div>
    );
  }
  if (!ticket || now === null) return <Skeleton className="max-w-xl" label="Memuat tiket" />;

  const zone = ticket.location.timezone;
  const opens = Date.parse(ticket.checkIn.opensAt);
  const open = ticket.status === "BOOKED" && now >= opens && now < Date.parse(ticket.checkIn.deadlineAt);
  return (
    <div className="grid max-w-xl gap-6">
      <div className="grid gap-2">
        {back}
        <h1 className="text-3xl font-extrabold tracking-tight sm:text-4xl">Check-in tiket {ticket.queueNumber}</h1>
        {open && <p className="text-lg">Paling lambat pukul {formatTime(ticket.checkIn.deadlineAt, zone)} di {ticket.location.name}.</p>}
      </div>
      {!open && ticket.status !== "BOOKED" && (
        <Notice>
          <p className="flex flex-wrap items-center gap-2">
            Tiket ini berstatus <StatusBadge status={ticket.status} />, jadi tidak perlu check-in lagi.
          </p>
        </Notice>
      )}
      {!open && ticket.status === "BOOKED" && (
        <Notice tone="warning">
          <p className="font-bold">{now < opens ? `Check-in dibuka pukul ${formatTime(ticket.checkIn.opensAt, zone)}.` : "Batas check-in sudah lewat. Temui petugas untuk mendaftar ulang."}</p>
        </Notice>
      )}
      {open && (
        <>
          <section aria-labelledby="pindai" className="grid gap-3">
            <h2 className="text-xl font-bold" id="pindai">
              Pindai QR di lokasi
            </h2>
            <p>Arahkan kamera ke kode QR check-in yang ditampilkan petugas. Kode berganti beberapa menit sekali, jadi gunakan yang sedang tampil.</p>
            <Scanner onScan={scan} paused={checkIn.pending} />
            <div className="grid gap-3" role="status">
              {checkIn.pending && <p className="font-bold">Mencatat kedatangan Anda</p>}
              {unreadable && (
                <Notice tone="error">
                  <p className="font-bold">Ini bukan QR check-in Antrein. Pindai QR yang ditampilkan petugas.</p>
                </Notice>
              )}
            </div>
            <ErrorNotice error={checkIn.error} />
          </section>
          <section aria-labelledby="bantuan" className="grid gap-2 border-t-2 border-ink pt-5">
            <h2 className="text-xl font-bold" id="bantuan">
              Tidak bisa memindai?
            </h2>
            <p>
              Tunjukkan kode tiket <strong className="font-number text-2xl tracking-wide">{ticket.bookingCode}</strong> kepada petugas. Petugas dapat mencatat kedatangan Anda.
            </p>
          </section>
        </>
      )}
    </div>
  );
}
