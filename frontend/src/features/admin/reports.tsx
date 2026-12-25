"use client";

import { useState, type FormEvent, type ReactNode } from "react";

import { Button } from "@/src/components/button";
import { DataTable, type Column } from "@/src/components/data-table";
import { SelectField, TextField } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { Empty, PageTitle, Skeleton } from "@/src/components/states";
import { statusLook } from "@/src/components/status";
import { serverNow } from "@/src/lib/api/clock";
import { catalogPath } from "@/src/lib/api/early";
import { useAction, useLoad } from "@/src/lib/api/hooks";
import type { Catalog, Location, Report, ReportMeasures, TicketStatus, User } from "@/src/lib/api/types";
import { downloadFile, internalExchange } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formText } from "@/src/lib/form";
import { addDays, formatDate, formatDateShort, formatDuration, formatNumber, formatPercent, localDate } from "@/src/lib/format";

import { ColumnChart, seriesFill } from "./column-chart";

type Filter = { from: string; to: string; locationId: string; serviceId: string; officerId: string; status: string };

const endings: TicketStatus[] = ["COMPLETED", "CANCELLED", "SKIPPED", "NO_SHOW", "EXPIRED"];

function toQuery(filter: Filter) {
  return new URLSearchParams(Object.entries(filter).filter(([, value]) => value !== "")).toString();
}

function Summary({ summary }: Readonly<{ summary: ReportMeasures }>) {
  const groups: { heading: string; facts: [string, string][] }[] = [
    {
      heading: "Tiket",
      facts: [
        ["Terbit", formatNumber(summary.created)],
        ["Daring", formatNumber(summary.online)],
        ["Di tempat", formatNumber(summary.walkIn)],
        ["Selesai", formatNumber(summary.completed)],
        ["Dibatalkan", formatNumber(summary.cancelled)],
        ["Pernah dilewati", formatNumber(summary.skipped)],
        ["Tidak hadir", `${formatNumber(summary.noShow)} (${formatPercent(summary.noShowRate)})`],
        ["Kedaluwarsa", formatNumber(summary.expired)],
      ],
    },
    {
      heading: "Waktu tunggu dari check-in sampai dilayani",
      facts: [
        ["Rata-rata", formatDuration(summary.averageWaitSeconds)],
        ["Median", formatDuration(summary.medianWaitSeconds)],
        ["Median selisih dari perkiraan", formatDuration(summary.medianEstimateErrorSeconds)],
      ],
    },
    {
      heading: "Lama pelayanan",
      facts: [
        ["Rata-rata", formatDuration(summary.averageServiceSeconds)],
        ["Median", formatDuration(summary.medianServiceSeconds)],
      ],
    },
    {
      heading: "Kuota",
      facts: [
        ["Terpakai", `${formatNumber(summary.consumed)} dari ${formatNumber(summary.capacity)}`],
        ["Pemakaian", formatPercent(summary.utilization)],
      ],
    },
  ];
  return (
    <div className="grid gap-x-10 gap-y-6 md:grid-cols-2 xl:grid-cols-4">
      {groups.map((group) => (
        <section className="border-t-2 border-ink pt-3" key={group.heading}>
          <h2 className="font-bold">{group.heading}</h2>
          <dl className="mt-2 grid grid-cols-[1fr_auto] gap-x-4 gap-y-1">
            {group.facts.map(([label, value]) => (
              <div className="contents" key={label}>
                <dt>{label}</dt>
                <dd className="text-right font-bold tabular-nums">{value}</dd>
              </div>
            ))}
          </dl>
        </section>
      ))}
    </div>
  );
}

function measures<Row extends ReportMeasures>(): Column<Row>[] {
  return [
    { key: "created", label: "Terbit", numeric: true, cell: (row) => formatNumber(row.created) },
    { key: "completed", label: "Selesai", numeric: true, cell: (row) => formatNumber(row.completed) },
    { key: "noShow", label: "Tidak hadir", numeric: true, cell: (row) => formatNumber(row.noShow) },
    { key: "cancelled", label: "Dibatalkan", numeric: true, cell: (row) => formatNumber(row.cancelled) },
    { key: "wait", label: "Median tunggu", numeric: true, cell: (row) => formatDuration(row.medianWaitSeconds) },
    { key: "duration", label: "Median layanan", numeric: true, cell: (row) => formatDuration(row.medianServiceSeconds) },
    { key: "capacity", label: "Kuota terpakai", numeric: true, cell: (row) => formatPercent(row.utilization) },
  ];
}

function daily(report: Report) {
  const totals = new Map<string, number>();
  for (let date = report.from; date <= report.to; date = addDays(date, 1)) totals.set(date, 0);
  for (const day of report.days) totals.set(day.date, (totals.get(day.date) ?? 0) + day.created);
  return [...totals].map(([date, created]) => ({ label: formatDateShort(date).replace(/^\S+ /, ""), detail: formatDate(date), values: { created } }));
}

function hourly(report: Report) {
  const known = new Map(report.hours.map((hour) => [hour.hour, hour]));
  const used = report.hours.filter((hour) => hour.registered + hour.arrived > 0).map((hour) => hour.hour);
  const first = Math.min(...used);
  const last = Math.max(...used);
  return Array.from({ length: used.length === 0 ? 0 : last - first + 1 }, (_, index) => {
    const hour = first + index;
    const clock = `${String(hour).padStart(2, "0")}.00`;
    return { label: clock, detail: `Pukul ${clock} sampai ${String(hour).padStart(2, "0")}.59`, values: { registered: known.get(hour)?.registered ?? 0, arrived: known.get(hour)?.arrived ?? 0 } };
  });
}

function Section({ title, note, children }: Readonly<{ title: string; note?: string; children: ReactNode }>) {
  return (
    <section className="grid gap-3">
      <h2 className="text-xl font-bold">{title}</h2>
      {note && <p className="max-w-prose text-ink-soft">{note}</p>}
      {children}
    </section>
  );
}

function Result({ report }: Readonly<{ report: Report }>) {
  const hours = hourly(report);
  const lead = <Row extends { name: string }>(label: string): Column<Row> => ({ key: "name", label, lead: true, cell: (row) => <strong>{row.name}</strong> });
  if (report.summary.created === 0 && report.archive.length === 0) {
    return (
      <Empty title="Belum ada tiket dalam rentang ini">
        <p>Pilih rentang tanggal lain atau lepas sebagian filter.</p>
      </Empty>
    );
  }
  return (
    <div className="grid gap-10">
      <Summary summary={report.summary} />
      <div className="grid gap-6 2xl:grid-cols-2">
        <ColumnChart data={daily(report)} series={[{ key: "created", label: "Tiket terbit", fill: seriesFill.first }]} title="Tiket terbit per hari" />
        {hours.length > 0 && (
          <ColumnChart
            data={hours}
            series={[
              { key: "registered", label: "Mendaftar", fill: seriesFill.first },
              { key: "arrived", label: "Check-in", fill: seriesFill.second },
            ]}
            title="Jam mendaftar dan check-in"
          />
        )}
      </div>
      {report.services.length > 0 && (
        <Section title="Per layanan">
          <DataTable caption="Laporan per layanan" columns={[lead("Layanan"), ...measures<Report["services"][number]>()]} rowKey={(row) => row.id} rows={report.services} />
        </Section>
      )}
      {report.locations.length > 1 && (
        <Section title="Per lokasi">
          <DataTable caption="Laporan per lokasi" columns={[lead("Lokasi"), ...measures<Report["locations"][number]>()]} rowKey={(row) => row.id} rows={report.locations} />
        </Section>
      )}
      {report.officers.length > 0 && (
        <Section note="Angka ini menggambarkan beban kerja loket, bukan penilaian kinerja. Lama pelayanan bergantung pada jenis kebutuhan pelanggan." title="Per petugas dan loket">
          <DataTable
            caption="Laporan per petugas dan loket"
            columns={[
              { key: "name", label: "Petugas", lead: true, cell: (row) => <strong>{row.officerName}</strong> },
              { key: "counter", label: "Loket", cell: (row) => `${row.counterNumber}, ${row.locationName}` },
              { key: "calls", label: "Panggilan", numeric: true, cell: (row) => formatNumber(row.calls) },
              { key: "completed", label: "Selesai", numeric: true, cell: (row) => formatNumber(row.completed) },
              { key: "average", label: "Rata-rata layanan", numeric: true, cell: (row) => formatDuration(row.averageServiceSeconds) },
              { key: "median", label: "Median layanan", numeric: true, cell: (row) => formatDuration(row.medianServiceSeconds) },
            ]}
            rowKey={(row) => `${row.officerId}-${row.locationName}-${row.counterNumber}`}
            rows={report.officers}
          />
        </Section>
      )}
      {report.days.length > 0 && (
        <Section title="Per hari dan layanan">
          <DataTable
            caption="Laporan per hari dan layanan"
            columns={[
              { key: "date", label: "Tanggal", lead: true, cell: (row) => <strong>{formatDateShort(row.date)}</strong> },
              { key: "service", label: "Layanan", cell: (row) => (report.locations.length > 1 ? `${row.serviceName}, ${row.locationName}` : row.serviceName) },
              ...measures<Report["days"][number]>(),
            ]}
            rowKey={(row) => `${row.date}-${row.serviceId}`}
            rows={report.days}
          />
        </Section>
      )}
      {report.archive.length > 0 && (
        <Section note="Tiket yang lebih lama dari 90 hari sudah dihapus. Yang tersisa hanya jumlah harian, dan angka di bawah 10 tidak ditampilkan supaya tidak mengarah ke orang tertentu." title="Ringkasan lama">
          <DataTable
            caption="Ringkasan setelah data tiket dihapus"
            columns={[
              { key: "date", label: "Tanggal", lead: true, cell: (row) => <strong>{formatDateShort(row.date)}</strong> },
              { key: "service", label: "Layanan", cell: (row) => `${row.serviceName}, ${row.locationName}` },
              { key: "created", label: "Terbit", numeric: true, cell: (row) => (row.created === null ? "Kurang dari 10" : formatNumber(row.created)) },
              { key: "completed", label: "Selesai", numeric: true, cell: (row) => (row.completed === null ? "Kurang dari 10" : formatNumber(row.completed)) },
              { key: "wait", label: "Rata-rata tunggu", numeric: true, cell: (row) => (row.averageWaitMinutes === null ? "Tidak ditampilkan" : `${row.averageWaitMinutes} menit`) },
            ]}
            rowKey={(row) => `${row.date}-${row.locationName}-${row.serviceName}`}
            rows={report.archive}
          />
        </Section>
      )}
    </div>
  );
}

function View({ location }: Readonly<{ location: Location }>) {
  const { can, locations } = useSession();
  const full = can("reports.read");
  const today = localDate(location.timezone, serverNow());
  const [filter, setFilter] = useState<Filter>({ from: addDays(today, -6), to: today, locationId: location.id, serviceId: "", officerId: "", status: "" });
  const [place, setPlace] = useState(location.id);
  const code = locations.find((item) => item.id === place)?.code;
  const catalog = useLoad<Catalog>(code ? catalogPath(code) : null);
  const users = useLoad<User[]>(can("users.manage") ? "/api/v1/admin/users" : null, internalExchange);
  const { data, error, loading, reload } = useLoad<Report>(`/api/v1/reports/queues?${toQuery(filter)}`, internalExchange);
  const download = useAction((query: string) => downloadFile(`/api/v1/reports/queues.csv?${query}`, `antrein-laporan-${filter.from}-${filter.to}.csv`));
  // Officers seen in the current report are enough for supervisors, who cannot list accounts.
  const officers = new Map([...(users.data ?? []).map((user): [string, string] => [user.id, user.name]), ...(data?.officers ?? []).map((row): [string, string] => [row.officerId, row.officerName])]);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const read = (name: string) => formText(form, name);
    setFilter({ from: read("from"), to: read("to"), locationId: place, serviceId: read("serviceId"), officerId: read("officerId"), status: read("status") });
    reload();
  }
  return (
    <div className="grid gap-8">
      <PageTitle
        actions={
          full && (
            <Button icon="download" look="secondary" onClick={() => void download.run(toQuery(filter))} pending={download.pending} pendingLabel="Menyiapkan berkas">
              Unduh CSV
            </Button>
          )
        }
        title={full ? "Laporan antrean" : "Laporan kerja saya"}
      />
      <ErrorNotice error={download.error} />
      <form className="grid items-end gap-4 sm:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-[repeat(6,minmax(0,1fr))_auto]" onSubmit={submit} role="search">
        <TextField defaultValue={filter.from} error={error?.fields.from} label="Dari tanggal" max={today} name="from" type="date" />
        <TextField defaultValue={filter.to} error={error?.fields.to} label="Sampai tanggal" name="to" type="date" />
        <SelectField label="Lokasi" name="locationId" onChange={(event) => setPlace(event.target.value)} value={place}>
          {locations.length > 1 && <option value="">Semua lokasi saya</option>}
          {locations.map((item) => (
            <option key={item.id} value={item.id}>
              {item.name}
            </option>
          ))}
        </SelectField>
        <SelectField disabled={!code} label="Layanan" name="serviceId">
          <option value="">Semua layanan</option>
          {catalog.data?.services.map((service) => (
            <option key={service.id} value={service.id}>
              {service.name}
            </option>
          ))}
        </SelectField>
        {full && (
          <SelectField label="Petugas" name="officerId">
            <option value="">Semua petugas</option>
            {[...officers].map(([id, name]) => (
              <option key={id} value={id}>
                {name}
              </option>
            ))}
          </SelectField>
        )}
        <SelectField label="Status akhir" name="status">
          <option value="">Semua status</option>
          {endings.map((status) => (
            <option key={status} value={status}>
              {statusLook[status].label}
            </option>
          ))}
        </SelectField>
        <Button pending={loading && data !== null} type="submit">
          Tampilkan
        </Button>
      </form>
      {error && <ErrorNotice error={error} onRetry={reload} />}
      {!data && !error && <Skeleton label="Menyusun laporan" rows={4} />}
      {data && <Result report={data} />}
    </div>
  );
}

export function Reports() {
  const { location } = useSession();
  return location && <View key={location.id} location={location} />;
}
