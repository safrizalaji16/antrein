"use client";

import { useState, type FormEvent } from "react";

import { Button } from "@/src/components/button";
import { DataTable, type Column } from "@/src/components/data-table";
import { SelectField, TextField } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { Empty, PageTitle, Skeleton } from "@/src/components/states";
import { StatusBadge, statusLook } from "@/src/components/status";
import { serverNow } from "@/src/lib/api/clock";
import { usePages } from "@/src/lib/api/hooks";
import type { Location, StaffTicket, TicketStatus } from "@/src/lib/api/types";
import { internalExchange } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formText } from "@/src/lib/form";
import { formatClock, localDate } from "@/src/lib/format";
import { sourceLabel } from "@/src/lib/labels";

import { useServiceNames } from "./counter-session";
import { TicketDetail } from "./ticket-detail";

type Filter = { date: string; serviceId: string; status: string; q: string };

function query(locationId: string, filter: Filter) {
  const params = new URLSearchParams({ locationId, pageSize: "50" });
  for (const [key, value] of Object.entries(filter)) if (value) params.set(key, value);
  return `/api/v1/staff/queues?${params}`;
}

function List({ location }: Readonly<{ location: Location }>) {
  const services = useServiceNames(location.id);
  const [filter, setFilter] = useState<Filter>(() => ({ date: localDate(location.timezone, serverNow()), serviceId: "", status: "", q: "" }));
  const [selected, setSelected] = useState<string | null>(null);
  const path = query(location.id, filter);
  const { rows, error, hasMore, loadMore, loadingMore, reload } = usePages<StaffTicket>(path, internalExchange);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setFilter({ date: formText(data, "date"), serviceId: formText(data, "serviceId"), status: formText(data, "status"), q: formText(data, "q") });
    reload();
  }

  const columns: Column<StaffTicket>[] = [
    { key: "number", label: "Nomor", lead: true, cell: (row) => <span className="font-number text-3xl leading-none font-bold">{row.queueNumber}</span> },
    { key: "status", label: "Status", cell: (row) => <StatusBadge status={row.status} /> },
    { key: "customer", label: "Pelanggan", cell: (row) => `${row.customerAlias}, ${row.maskedPhone}` },
    { key: "service", label: "Layanan", cell: (row) => row.serviceName },
    { key: "source", label: "Pendaftaran", cell: (row) => `${sourceLabel[row.source]}, ${formatClock(row.bookedAt, location.timezone)}` },
    { key: "counter", label: "Loket", numeric: true, cell: (row) => row.counter?.number ?? "Belum" },
    {
      key: "open",
      label: "",
      cell: (row) => (
        <Button look="secondary" onClick={() => setSelected(row.id)} size="small">
          Buka<span className="sr-only"> tiket {row.queueNumber}</span>
        </Button>
      ),
    },
  ];

  return (
    <div className="grid gap-6">
      <PageTitle title="Daftar antrean">
        <p>Cari dengan nomor antrean, kode tiket, nama lengkap, atau nomor telepon yang persis sama.</p>
      </PageTitle>
      <form className="grid items-end gap-4 sm:grid-cols-2 xl:grid-cols-[1.6fr_1fr_1fr_1fr_auto]" onSubmit={submit} role="search">
        <TextField autoComplete="off" label="Cari" maxLength={80} name="q" type="search" />
        <TextField defaultValue={filter.date} label="Tanggal" name="date" type="date" />
        <SelectField label="Layanan" name="serviceId">
          <option value="">Semua layanan</option>
          {Object.entries(services).map(([id, name]) => (
            <option key={id} value={id}>
              {name}
            </option>
          ))}
        </SelectField>
        <SelectField label="Status" name="status">
          <option value="">Semua status</option>
          {(Object.keys(statusLook) as TicketStatus[]).map((status) => (
            <option key={status} value={status}>
              {statusLook[status].label}
            </option>
          ))}
        </SelectField>
        <Button icon="search" type="submit">
          Cari
        </Button>
      </form>
      {error && <ErrorNotice error={error} onRetry={reload} />}
      {!rows && !error && <Skeleton label="Memuat antrean" />}
      {rows?.length === 0 && (
        <Empty title="Tidak ada tiket yang cocok">
          <p>Ubah tanggal, status, atau kata kunci. Nama dan nomor telepon harus ditulis lengkap.</p>
        </Empty>
      )}
      {rows && rows.length > 0 && <DataTable caption="Daftar tiket antrean" columns={columns} rowKey={(row) => row.id} rows={rows} />}
      {hasMore && (
        <Button className="justify-self-start" look="secondary" onClick={() => void loadMore()} pending={loadingMore} pendingLabel="Memuat">
          Tampilkan lebih banyak
        </Button>
      )}
      {selected && <TicketDetail id={selected} onChanged={reload} onClose={() => setSelected(null)} timezone={location.timezone} />}
    </div>
  );
}

export function QueueList() {
  const { location } = useSession();
  return location && <List key={location.id} location={location} />;
}
