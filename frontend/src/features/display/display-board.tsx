"use client";

import { useEffect } from "react";

import { Icon } from "@/src/components/icons";
import { statusLook } from "@/src/components/status";
import { useLive, useNow } from "@/src/lib/api/hooks";
import type { Display, DisplayCall } from "@/src/lib/api/types";
import { cx } from "@/src/lib/cx";
import { formatClock, formatTime } from "@/src/lib/format";

import { VoicePanel } from "./voice-panel";

/** Keeps the television awake while the board is visible, where supported. */
function useWakeLock() {
  useEffect(() => {
    if (!("wakeLock" in navigator)) return;
    let lock: WakeLockSentinel | null = null;
    const request = () => {
      if (document.visibilityState !== "visible") return;
      navigator.wakeLock.request("screen").then(
        (granted) => {
          lock = granted;
        },
        () => undefined, // Battery saver may refuse; the board still works.
      );
    };
    request();
    document.addEventListener("visibilitychange", request);
    return () => {
      document.removeEventListener("visibilitychange", request);
      void lock?.release();
    };
  }, []);
}

function CallSlip({ call, latest }: Readonly<{ call: DisplayCall; latest: boolean }>) {
  const look = statusLook[call.status];
  return (
    <li className={cx("slip text-ink", look.slip, latest ? "animate-print md:col-span-2" : "")} key={call.callId}>
      <div className={cx("grid items-end gap-x-8 gap-y-2 px-6 pt-5 pb-6", latest ? "md:grid-cols-[minmax(0,1fr)_auto] md:px-10 md:pt-8 md:pb-10" : "grid-cols-[minmax(0,1fr)_auto]")}>
        <div className="min-w-0">
          <p className="flex items-center gap-2 text-lg font-bold">
            <Icon className="size-6" name={look.icon} />
            {look.label}
          </p>
          <p className={cx("font-number leading-[0.86] font-bold tracking-tight whitespace-nowrap", latest ? "text-[clamp(5.5rem,17vw,19rem)]" : "text-[clamp(3.75rem,7vw,8rem)]")}>{call.number}</p>
        </div>
        <div className={latest ? "md:text-right" : "text-right"}>
          <p className={latest ? "text-2xl font-bold" : "text-lg font-bold"}>Loket</p>
          <p className={cx("font-number leading-[0.86] font-bold", latest ? "text-[clamp(5.5rem,17vw,19rem)]" : "text-[clamp(3.75rem,7vw,8rem)]")}>{call.counterNumber}</p>
          <p className="text-lg">{call.counterName}</p>
        </div>
      </div>
    </li>
  );
}

export function DisplayBoard({ code }: Readonly<{ code: string }>) {
  const base = `/api/v1/displays/${encodeURIComponent(code)}`;
  const live = useLive<Display>(base, `${base}/events`);
  const now = useNow(5000);
  useWakeLock();
  const { data, error } = live;
  const missing = error?.status === 404;
  const late = live.connection === "stale" || live.connection === "offline";
  const newest = data?.current.filter((call) => call.status === "CALLED").sort((a, b) => Date.parse(b.calledAt) - Date.parse(a.calledAt))[0] ?? null;
  const others = data?.current.filter((call) => call.callId !== newest?.callId) ?? [];

  return (
    <main className="flex min-h-dvh flex-col bg-ink text-white" id="konten">
      <header className="flex flex-wrap items-center justify-between gap-x-8 gap-y-2 px-5 pt-4 md:px-10 md:pt-6">
        <h1 className="text-2xl font-extrabold md:text-4xl">{data ? data.location.name : "Layar antrean publik"}</h1>
        <div className="flex flex-wrap items-center gap-x-2">
          {data && <VoicePanel calls={data.current} />}
          {data && now !== null && <p className="font-number text-4xl leading-none font-semibold tabular-nums md:text-5xl">{formatClock(new Date(now).toISOString(), data.location.timezone)}</p>}
        </div>
      </header>
      <div className="px-5 pt-3 md:px-10" role="status">
        {late && data && live.verifiedAt !== null && (
          <p className="flex items-center gap-3 rounded-control bg-paper px-4 py-3 text-xl font-bold text-ink">
            <Icon className="size-7" name="offline" />
            Layar belum diperbarui sejak pukul {formatTime(new Date(live.verifiedAt).toISOString(), data.location.timezone)}. Dengarkan panggilan petugas.
          </p>
        )}
      </div>
      {!data && (
        <div className="grid grow place-content-center gap-3 px-5 text-center" role="status">
          <p className="text-3xl font-bold">{missing ? "Lokasi ini tidak ditemukan" : error ? "Layar belum dapat terhubung" : "Menyiapkan layar antrean"}</p>
          <p className="text-xl">{missing ? "Periksa kode lokasi di alamat halaman." : error ? "Mencoba menyambung lagi. Dengarkan panggilan petugas." : "Nomor yang dipanggil akan tampil di sini."}</p>
        </div>
      )}
      {data && (
        <div className="grid grow content-start gap-8 px-5 py-6 md:px-10 xl:grid-cols-[minmax(0,1fr)_20rem]">
          {data.current.length === 0 ? (
            <div className="grid content-center gap-3 py-16">
              <p className="text-4xl font-extrabold md:text-6xl">{data.recent.length > 0 ? "Menunggu panggilan berikutnya" : "Belum ada nomor yang dipanggil"}</p>
              <p className="text-2xl">Silakan menunggu. Nomor Anda akan tampil di layar ini.</p>
            </div>
          ) : (
            <ul className="grid content-start gap-5 md:grid-cols-2">
              {newest && <CallSlip call={newest} key={newest.callId} latest />}
              {others.map((call) => (
                <CallSlip call={call} key={call.callId} latest={false} />
              ))}
            </ul>
          )}
          <section aria-labelledby="terakhir" className="grid content-start gap-3">
            <h2 className="text-2xl font-bold" id="terakhir">
              Panggilan terakhir
            </h2>
            {data.recent.length === 0 ? (
              <p className="text-xl">Belum ada.</p>
            ) : (
              <ol className="divide-y divide-white/30 border-y border-white/30">
                {data.recent.map((call) => (
                  <li className="flex items-baseline justify-between gap-4 py-2.5" key={call.callId}>
                    <span className="font-number text-5xl leading-none font-semibold">{call.number}</span>
                    <span className="text-xl">Loket {call.counterNumber}</span>
                  </li>
                ))}
              </ol>
            )}
          </section>
        </div>
      )}
    </main>
  );
}
