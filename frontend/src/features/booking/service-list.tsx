"use client";

import Link from "next/link";
import { useEffect } from "react";

import { ButtonLink, linkClass } from "@/src/components/button";
import { Icon } from "@/src/components/icons";
import { ErrorNotice } from "@/src/components/notice";
import { Empty, Skeleton } from "@/src/components/states";
import { catalogPath } from "@/src/lib/api/early";
import { useLoad } from "@/src/lib/api/hooks";
import type { Catalog, CatalogService } from "@/src/lib/api/types";
import { formatClock, formatDateShort, formatMinutes, formatNumber, formatTime } from "@/src/lib/format";
import { dateStateLabel, weekdayName } from "@/src/lib/labels";

import { DraftSlip } from "./draft-slip";

function today(service: CatalogService, timezone: string) {
  const { today: day, wait } = service;
  if (day.state !== "OPEN" || !day.startAt || !day.endAt) {
    const next = service.dates.find((date) => date.state === "OPEN" && date.date !== day.date);
    return (
      <p>
        <strong>Hari ini: {dateStateLabel[day.state].toLowerCase()}.</strong>{" "}
        {day.note && `${day.note}. `}
        {next ? `Tanggal terdekat ${formatDateShort(next.date)}.` : "Belum ada tanggal lain yang tersedia."}
      </p>
    );
  }
  return (
    <p>
      Hari ini {formatClock(day.startAt, timezone)} sampai {formatTime(day.endAt, timezone)}, sisa kuota {formatNumber(day.remaining)}.{" "}
      {wait.minutes === null ? "Perkiraan tunggu belum tersedia karena belum ada loket yang buka." : `Perkiraan tunggu sekarang ${formatMinutes(wait.minutes)}.`}
    </p>
  );
}

export function ServiceList({ code }: Readonly<{ code: string }>) {
  const { data, error, reload } = useLoad<Catalog>(catalogPath(code));
  useEffect(() => {
    const revisit = () => document.visibilityState === "visible" && reload();
    document.addEventListener("visibilitychange", revisit);
    return () => document.removeEventListener("visibilitychange", revisit);
  }, [reload]);

  if (error && !data) {
    return (
      <div className="grid max-w-xl gap-4">
        <h1 className="text-3xl font-bold">Layanan tidak dapat ditampilkan</h1>
        <ErrorNotice error={error} onRetry={error.status === 404 ? undefined : reload} />
        <ButtonLink className="justify-self-start" href="/" look="secondary">
          Pilih lokasi lain
        </ButtonLink>
      </div>
    );
  }
  if (!data) return <Skeleton className="max-w-xl" label="Memuat layanan" />;

  return (
    <div className="flex items-start justify-between gap-16">
      <div className="grid w-full max-w-xl gap-6">
        <div className="grid gap-2">
          <ButtonLink className="-ml-3 justify-self-start" href="/" icon="back" look="quiet" size="small">
            Ganti lokasi
          </ButtonLink>
          <h1 className="text-3xl font-extrabold tracking-tight sm:text-4xl">Pilih layanan</h1>
          <p className="flex items-start gap-2">
            <Icon className="mt-1 size-5" name="pin" />
            <span>
              {data.location.name}
              {data.location.address && `, ${data.location.address}`}
            </span>
          </p>
        </div>
        {data.services.length === 0 ? (
          <Empty title="Belum ada layanan di lokasi ini">
            <p>
              <Link className={linkClass} href="/">
                Pilih lokasi lain
              </Link>{" "}
              atau tanyakan langsung kepada petugas.
            </p>
          </Empty>
        ) : (
          <ul className="grid gap-4">
            {data.services.map((service) => {
              const bookable = service.dates.some((date) => date.state === "OPEN");
              return (
                <li className="grid gap-3 rounded-sheet bg-paper px-5 py-5" key={service.id}>
                  <h2 className="text-xl font-bold">{service.name}</h2>
                  {service.description && <p>{service.description}</p>}
                  {today(service, data.location.timezone)}
                  {service.requirements && (
                    <p>
                      <strong>Persiapan:</strong> {service.requirements}
                    </p>
                  )}
                  {service.hours.length > 0 && (
                    <details>
                      <summary className="w-fit cursor-pointer py-1.5 font-bold underline underline-offset-4">Jam layanan</summary>
                      <dl className="mt-1 grid w-fit grid-cols-[auto_auto] gap-x-6 gap-y-1">
                        {service.hours.map((hours) => (
                          <div className="contents" key={hours.weekday}>
                            <dt>{weekdayName(hours.weekday)}</dt>
                            <dd className="tabular-nums">
                              {hours.startTime.replace(":", ".")} sampai {hours.endTime.replace(":", ".")}
                            </dd>
                          </div>
                        ))}
                      </dl>
                    </details>
                  )}
                  {bookable ? (
                    <ButtonLink className="w-full sm:w-fit" href={`/book?location=${encodeURIComponent(data.location.code)}&service=${service.id}`}>
                      Pilih {service.name}
                    </ButtonLink>
                  ) : (
                    <p className="font-bold">Belum ada tanggal yang dapat dipilih.</p>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </div>
      <DraftSlip location={data.location.name} />
    </div>
  );
}
