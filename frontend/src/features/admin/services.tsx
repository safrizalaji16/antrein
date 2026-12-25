"use client";

import { useState } from "react";

import { Button } from "@/src/components/button";
import { DataTable, type Column } from "@/src/components/data-table";
import { TextArea, TextField } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { Empty, PageTitle, Skeleton } from "@/src/components/states";
import { useLoad } from "@/src/lib/api/hooks";
import type { RecordStatus, Service } from "@/src/lib/api/types";
import { internalExchange } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formText } from "@/src/lib/form";
import { formatNumber } from "@/src/lib/format";
import { recordStatusLabel } from "@/src/lib/labels";

import { ActiveField } from "./active-field";
import { FormDialog, formNumber } from "./form-dialog";
import { fromDraft, ServiceFieldsEditor, toDraft } from "./service-fields-editor";

/** QUEUE_POLICY_V1 defaults for a new service; each stays editable within its approved range. */
const rules = [
  { name: "expectedDurationMinutes", label: "Lama pelayanan (menit)", help: "Dipakai untuk perkiraan sebelum ada data nyata.", initial: 10 },
  { name: "dailyCapacity", label: "Kuota per hari", help: "Gabungan daring dan di tempat.", initial: 100 },
  { name: "bookingHorizonDays", label: "Pendaftaran dibuka (hari ke depan)", help: "0 berarti hanya hari ini, paling jauh 30.", initial: 7 },
  { name: "registrationCutoffMinutes", label: "Pendaftaran ditutup sebelum jam tutup (menit)", help: "0 sampai 240.", initial: 30 },
  { name: "checkInOpensBeforeMinutes", label: "Check-in dibuka sebelum perkiraan giliran (menit)", help: "Pelanggan belum dapat check-in sebelum waktu ini.", initial: 60 },
  { name: "arrivalToleranceMinutes", label: "Toleransi terlambat (menit)", help: "Dihitung dari perkiraan giliran.", initial: 15 },
] as const;

function ServiceForm({ service, locationId, onClose, onSaved }: Readonly<{ service: Service | null; locationId: string; onClose: () => void; onSaved: () => void }>) {
  const [fields, setFields] = useState(() => toDraft(service?.fields ?? []));
  return (
    <FormDialog
      onClose={onClose}
      onSaved={onSaved}
      read={(data) => ({
        ...(service ? {} : { locationId, code: formText(data, "code").toUpperCase() }),
        prefix: formText(data, "prefix").toUpperCase(),
        name: formText(data, "name"),
        description: formText(data, "description"),
        requirements: formText(data, "requirements"),
        ...Object.fromEntries(rules.map((rule) => [rule.name, formNumber(data, rule.name)])),
        fields: fromDraft(fields),
        status: (formText(data, "status") || "ACTIVE") as RecordStatus,
      })}
      submitLabel={service ? "Simpan perubahan" : "Tambah layanan"}
      target={service ? { method: "PUT", path: `/api/v1/admin/services/${service.id}` } : { method: "POST", path: "/api/v1/admin/services" }}
      title={service ? `Ubah ${service.name}` : "Tambah layanan"}
      wide
    >
      {(errors) => (
        <>
          <div className="grid gap-5 sm:grid-cols-2">
            <TextField className="sm:col-span-2" defaultValue={service?.name} error={errors.name} label="Nama layanan" maxLength={120} name="name" />
            {!service && <TextField autoCapitalize="characters" error={errors.code} help="2 sampai 12 huruf kapital atau angka, tidak dapat diubah." label="Kode" maxLength={12} name="code" />}
            <TextField
              autoCapitalize="characters"
              defaultValue={service?.prefix}
              error={errors.prefix}
              help={service && service.activeTickets > 0 ? "Terkunci karena masih ada tiket aktif." : "Contoh: CS menjadi CS-001."}
              label="Awalan nomor"
              maxLength={4}
              name="prefix"
              readOnly={Boolean(service && service.activeTickets > 0)}
            />
            <TextArea className="sm:col-span-2" defaultValue={service?.description} error={errors.description} label="Keterangan singkat" maxLength={300} name="description" optional rows={2} />
            <TextArea className="sm:col-span-2" defaultValue={service?.requirements} error={errors.requirements} help="Yang perlu disiapkan pelanggan." label="Persiapan" maxLength={500} name="requirements" optional rows={2} />
            {rules.map((rule) => (
              <TextField defaultValue={service?.[rule.name] ?? rule.initial} error={errors[rule.name]} help={rule.help} inputMode="numeric" key={rule.name} label={rule.label} min={0} name={rule.name} type="number" />
            ))}
          </div>
          <ServiceFieldsEditor errors={errors} fields={fields} onChange={setFields} />
          {service && <ActiveField error={errors.status} help="Layanan nonaktif tidak menerima pendaftaran baru. Tiket yang sudah terbit tetap dilayani." value={service.status} />}
        </>
      )}
    </FormDialog>
  );
}

export function Services() {
  const { location } = useSession();
  const { data, error, reload } = useLoad<Service[]>(location ? `/api/v1/admin/services?locationId=${location.id}` : null, internalExchange);
  const [editing, setEditing] = useState<Service | "new" | null>(null);
  if (!location) return null;
  const columns: Column<Service>[] = [
    { key: "name", label: "Layanan", lead: true, cell: (row) => <span className="text-lg font-bold">{row.name}</span> },
    { key: "prefix", label: "Awalan", cell: (row) => <span className="font-number text-2xl font-bold">{row.prefix}</span> },
    { key: "capacity", label: "Kuota per hari", numeric: true, cell: (row) => formatNumber(row.dailyCapacity) },
    { key: "duration", label: "Lama pelayanan", numeric: true, cell: (row) => `${row.expectedDurationMinutes} menit` },
    { key: "active", label: "Tiket aktif", numeric: true, cell: (row) => formatNumber(row.activeTickets) },
    { key: "status", label: "Status", cell: (row) => recordStatusLabel[row.status] },
    {
      key: "edit",
      label: "",
      cell: (row) => (
        <Button look="secondary" onClick={() => setEditing(row)} size="small">
          Ubah<span className="sr-only"> {row.name}</span>
        </Button>
      ),
    },
  ];
  return (
    <div className="grid gap-6">
      <PageTitle
        actions={
          <Button icon="plus" onClick={() => setEditing("new")}>
            Tambah layanan
          </Button>
        }
        title="Layanan"
      >
        <p>Layanan di {location.name}. Setelah menambah layanan, isi jam di Jadwal dan hubungkan ke Loket.</p>
      </PageTitle>
      {error && <ErrorNotice error={error} onRetry={reload} />}
      {!data && !error && <Skeleton label="Memuat layanan" />}
      {data?.length === 0 && (
        <Empty title="Belum ada layanan di lokasi ini">
          <p>Tambah layanan supaya pelanggan dapat mengambil nomor.</p>
        </Empty>
      )}
      {data && data.length > 0 && <DataTable caption="Daftar layanan" columns={columns} rowKey={(row) => row.id} rows={data} />}
      {editing && (
        <ServiceForm
          locationId={location.id}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            reload();
          }}
          service={editing === "new" ? null : editing}
        />
      )}
    </div>
  );
}
