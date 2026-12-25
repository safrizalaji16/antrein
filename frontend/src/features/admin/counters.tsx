"use client";

import { useState } from "react";

import { Button } from "@/src/components/button";
import { DataTable, type Column } from "@/src/components/data-table";
import { Checkbox, FieldError, TextField } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { Empty, PageTitle, Skeleton } from "@/src/components/states";
import { useLoad } from "@/src/lib/api/hooks";
import type { Counter, RecordStatus, Service } from "@/src/lib/api/types";
import { internalExchange } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formText } from "@/src/lib/form";
import { recordStatusLabel } from "@/src/lib/labels";

import { ActiveField } from "./active-field";
import { FormDialog, formNumber } from "./form-dialog";

function CounterForm({ counter, locationId, services, onClose, onSaved }: Readonly<{ counter: Counter | null; locationId: string; services: Service[]; onClose: () => void; onSaved: () => void }>) {
  return (
    <FormDialog
      onClose={onClose}
      onSaved={onSaved}
      read={(data) => ({
        ...(counter ? {} : { locationId }),
        number: formNumber(data, "number"),
        name: formText(data, "name"),
        serviceIds: data.getAll("serviceIds"),
        status: (formText(data, "status") || "ACTIVE") as RecordStatus,
      })}
      submitLabel={counter ? "Simpan perubahan" : "Tambah loket"}
      target={counter ? { method: "PUT", path: `/api/v1/admin/counters/${counter.id}` } : { method: "POST", path: "/api/v1/admin/counters" }}
      title={counter ? `Ubah loket ${counter.number}` : "Tambah loket"}
    >
      {(errors) => (
        <>
          <TextField defaultValue={counter?.number} error={errors.number} help="Nomor yang disebut saat memanggil, 1 sampai 999." inputMode="numeric" label="Nomor loket" max={999} min={1} name="number" type="number" />
          <TextField defaultValue={counter?.name} error={errors.name} label="Nama loket" maxLength={60} name="name" />
          <fieldset aria-describedby={errors.serviceIds ? "layanan-loket-error" : undefined} className="grid">
            <legend className="font-bold">Layanan yang ditangani</legend>
            {services.map((service) => (
              <Checkbox defaultChecked={counter?.serviceIds.includes(service.id)} key={service.id} name="serviceIds" value={service.id}>
                {service.name}
                {service.status === "INACTIVE" && " (nonaktif)"}
              </Checkbox>
            ))}
            <FieldError error={errors.serviceIds} id="layanan-loket" />
          </fieldset>
          {counter && <ActiveField error={errors.status} help="Tutup sesi loket ini sebelum menonaktifkannya." value={counter.status} />}
        </>
      )}
    </FormDialog>
  );
}

export function Counters() {
  const { location } = useSession();
  const query = location ? `?locationId=${location.id}` : "";
  const { data, error, reload } = useLoad<Counter[]>(location ? `/api/v1/admin/counters${query}` : null, internalExchange);
  const services = useLoad<Service[]>(location ? `/api/v1/admin/services${query}` : null, internalExchange);
  const [editing, setEditing] = useState<Counter | "new" | null>(null);
  if (!location) return null;
  const names = new Map(services.data?.map((service) => [service.id, service.name]));
  const columns: Column<Counter>[] = [
    { key: "number", label: "Nomor", lead: true, cell: (row) => <span className="font-number text-3xl leading-none font-bold">{row.number}</span> },
    { key: "name", label: "Nama", cell: (row) => <span className="font-bold">{row.name}</span> },
    { key: "services", label: "Layanan", cell: (row) => row.serviceIds.map((id) => names.get(id) ?? "Layanan").join(", ") },
    { key: "session", label: "Petugas", cell: (row) => row.session?.officerName ?? "Tidak dibuka" },
    { key: "status", label: "Status", cell: (row) => recordStatusLabel[row.status] },
    {
      key: "edit",
      label: "",
      cell: (row) => (
        <Button look="secondary" onClick={() => setEditing(row)} size="small">
          Ubah<span className="sr-only"> loket {row.number}</span>
        </Button>
      ),
    },
  ];
  return (
    <div className="grid gap-6">
      <PageTitle
        actions={
          <Button disabled={!services.data?.length} icon="plus" onClick={() => setEditing("new")}>
            Tambah loket
          </Button>
        }
        title="Loket"
      >
        <p>Loket di {location.name} dan layanan yang ditangani masing-masing.</p>
      </PageTitle>
      {(error ?? services.error) && (
        <ErrorNotice
          error={error ?? services.error}
          onRetry={() => {
            reload();
            services.reload();
          }}
        />
      )}
      {!data && !error && <Skeleton label="Memuat loket" />}
      {data?.length === 0 && (
        <Empty title="Belum ada loket di lokasi ini">
          <p>{services.data?.length ? "Tambah loket supaya petugas dapat mulai memanggil." : "Tambah layanan lebih dulu, lalu buat loketnya."}</p>
        </Empty>
      )}
      {data && data.length > 0 && <DataTable caption="Daftar loket" columns={columns} rowKey={(row) => row.id} rows={data} />}
      {editing && services.data && (
        <CounterForm
          counter={editing === "new" ? null : editing}
          locationId={location.id}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            reload();
          }}
          services={services.data}
        />
      )}
    </div>
  );
}
