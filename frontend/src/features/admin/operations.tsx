"use client";

import { Button } from "@/src/components/button";
import { ConnectionNotice } from "@/src/components/connection";
import { DataTable, type Column } from "@/src/components/data-table";
import { Icon } from "@/src/components/icons";
import { ErrorNotice } from "@/src/components/notice";
import { PageTitle, Skeleton } from "@/src/components/states";
import { statusLook } from "@/src/components/status";
import { useLive, useNow } from "@/src/lib/api/hooks";
import type { Location, Operations, OperationsCounter, OperationsService, StaffTicket, TicketStatus } from "@/src/lib/api/types";
import { internalExchange } from "@/src/lib/auth/client";
import { cx } from "@/src/lib/cx";
import { formatDate, formatMinutes, formatNumber, formatTime } from "@/src/lib/format";
import { dateStateLabel } from "@/src/lib/labels";

const statuses: TicketStatus[] = ["BOOKED", "CHECKED_IN", "CALLED", "SERVING", "SKIPPED", "COMPLETED", "NO_SHOW", "CANCELLED", "EXPIRED"];

/** Reasons a supervisor should look at a service now, in plain words. */
export function concerns(service: OperationsService) {
  const waiting = service.counts.CHECKED_IN ?? 0;
  const found: string[] = [];
  if (waiting > 0 && service.activeCounters === 0) found.push(`${waiting} pelanggan menunggu tetapi belum ada loket yang buka.`);
  if (service.flags.includes("MAY_EXCEED_CLOSING")) found.push("Antrean diperkirakan melewati jam tutup.");
  if (service.state === "FULL") found.push("Kuota hari ini sudah habis.");
  return found;
}

function Waiting({ since }: Readonly<{ since: string | null }>) {
  const now = useNow(15_000);
  if (!since) return "Tidak ada";
  return now === null ? "Menghitung" : formatMinutes((now - Date.parse(since)) / 60_000);
}

function CounterTile({ counter, onOpen }: Readonly<{ counter: OperationsCounter; onOpen: (ticket: StaffTicket) => void }>) {
  const { ticket } = counter;
  return (
    <li className={cx("grid content-start gap-2 rounded-control p-4", ticket ? statusLook[ticket.status].slip : "bg-paper", !counter.sessionId && "bg-transparent outline-2 -outline-offset-2 outline-edge/60 outline-dashed")}>
      <div className="flex items-baseline gap-3">
        <span className="font-number text-4xl leading-none font-bold">{counter.number}</span>
        <span className="min-w-0 truncate font-bold">{counter.name}</span>
      </div>
      <p className="text-base">{counter.officerName ?? "Tidak dibuka"}</p>
      {ticket ? (
        <button className="flex min-h-11 items-center gap-2 text-left font-bold underline underline-offset-4" onClick={() => onOpen(ticket)} type="button">
          <Icon name={statusLook[ticket.status].icon} />
          {ticket.queueNumber}, {statusLook[ticket.status].label.toLowerCase()}
        </button>
      ) : (
        counter.sessionId && <p>Siap memanggil</p>
      )}
    </li>
  );
}

export function OperationsView({ location, onOpenTicket }: Readonly<{ location: Location; onOpenTicket: (ticket: StaffTicket) => void }>) {
  const live = useLive<Operations>(`/api/v1/staff/operations?locationId=${location.id}`, `/api/v1/staff/realtime?locationId=${location.id}`, internalExchange);
  const { data, error, refresh } = live;
  if (error && !data) return <ErrorNotice error={error} onRetry={() => void refresh()} />;
  if (!data) return <Skeleton label="Memuat pantauan" rows={4} />;

  const alerts = data.services.map((service) => ({ service, found: concerns(service) })).filter(({ found }) => found.length > 0);
  const columns: Column<OperationsService>[] = [
    { key: "name", label: "Layanan", lead: true, cell: (row) => <span className="text-lg font-bold">{row.name}</span> },
    { key: "state", label: "Hari ini", cell: (row) => `${dateStateLabel[row.state]}${row.endAt && row.state !== "CLOSED" ? `, sampai ${formatTime(row.endAt, data.timezone)}` : ""}` },
    { key: "ready", label: "Siap dipanggil", numeric: true, cell: (row) => <strong>{formatNumber(row.counts.CHECKED_IN ?? 0)}</strong> },
    { key: "booked", label: "Belum check-in", numeric: true, cell: (row) => formatNumber(row.counts.BOOKED ?? 0) },
    { key: "longest", label: "Menunggu terlama", numeric: true, cell: (row) => <Waiting since={row.oldestWaitingSince} /> },
    { key: "estimate", label: "Perkiraan tunggu", numeric: true, cell: (row) => (row.estimatedMinutes === null ? "Belum ada" : formatMinutes(row.estimatedMinutes)) },
    { key: "counters", label: "Loket buka", numeric: true, cell: (row) => formatNumber(row.activeCounters) },
    { key: "capacity", label: "Kuota terpakai", numeric: true, cell: (row) => `${formatNumber(row.consumed)} dari ${formatNumber(row.capacity)}` },
  ];
  return (
    <div className="grid gap-9">
      <div>
        <ConnectionNotice state={live} timezone={data.timezone} />
        <PageTitle title="Operasional administrasi">
          <p>
            {location.name}, {formatDate(data.date)}
          </p>
        </PageTitle>
      </div>
      {alerts.length > 0 && (
        <section aria-labelledby="perhatian" className="grid gap-2 rounded-sheet bg-marigold px-5 py-4">
          <h2 className="flex items-center gap-2 text-xl font-bold" id="perhatian">
            <Icon className="size-6" name="warning" />
            Perlu perhatian
          </h2>
          <ul className="grid gap-1">
            {alerts.flatMap(({ service, found }) =>
              found.map((text) => (
                <li key={`${service.id}${text}`}>
                  <strong>{service.name}:</strong> {text}
                </li>
              )),
            )}
          </ul>
        </section>
      )}
      <section aria-labelledby="jumlah" className="grid gap-3">
        <h2 className="text-xl font-bold" id="jumlah">
          Tiket hari ini
        </h2>
        <dl className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-5 2xl:grid-cols-9">
          {statuses.map((status) => (
            <div className={cx("flex flex-col-reverse justify-end gap-1 rounded-control px-4 py-3", statusLook[status].slip)} key={status}>
              <dt className="flex items-center gap-1.5 text-base">
                <Icon className="size-4" name={statusLook[status].icon} />
                {statusLook[status].label}
              </dt>
              <dd className="font-number text-4xl leading-none font-bold">{formatNumber(data.totals[status] ?? 0)}</dd>
            </div>
          ))}
        </dl>
      </section>
      <section aria-labelledby="layanan" className="grid gap-3">
        <h2 className="text-xl font-bold" id="layanan">
          Layanan
        </h2>
        {data.services.length > 0 ? <DataTable caption="Keadaan tiap layanan" columns={columns} rowKey={(row) => row.id} rows={data.services} /> : <p>Belum ada layanan aktif di lokasi ini.</p>}
      </section>
      <section aria-labelledby="loket" className="grid gap-3">
        <h2 className="text-xl font-bold" id="loket">
          Loket
        </h2>
        {data.counters.length > 0 ? (
          <ul className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
            {data.counters.map((counter) => (
              <CounterTile counter={counter} key={counter.id} onOpen={onOpenTicket} />
            ))}
          </ul>
        ) : (
          <p>Belum ada loket aktif di lokasi ini.</p>
        )}
      </section>
      {data.skipped.length > 0 && (
        <section aria-labelledby="dilewati" className="grid gap-3">
          <h2 className="text-xl font-bold" id="dilewati">
            Dilewati dan masih dapat dipulihkan
          </h2>
          <ul className="flex flex-wrap gap-3">
            {data.skipped.map((ticket) => (
              <li className="flex items-center gap-4 rounded-control bg-pink px-4 py-3" key={ticket.id}>
                <span className="grid">
                  <span className="font-number text-3xl leading-none font-bold">{ticket.queueNumber}</span>
                  {ticket.restoreUntil && <span className="text-base">sampai {formatTime(ticket.restoreUntil, data.timezone)}</span>}
                </span>
                <Button look="secondary" onClick={() => onOpenTicket(ticket)} size="small">
                  Buka<span className="sr-only"> tiket {ticket.queueNumber}</span>
                </Button>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}

