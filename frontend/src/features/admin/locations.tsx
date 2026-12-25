"use client";

import { useState } from "react";

import { Button } from "@/src/components/button";
import { DataTable, type Column } from "@/src/components/data-table";
import { Checkbox, SelectField, TextArea, TextField } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { Empty, PageTitle, Skeleton } from "@/src/components/states";
import { useLoad } from "@/src/lib/api/hooks";
import type { Location, RecordStatus } from "@/src/lib/api/types";
import { internalExchange } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formText } from "@/src/lib/form";
import { recordStatusLabel } from "@/src/lib/labels";

import { ActiveField } from "./active-field";
import { FormDialog, formNumber } from "./form-dialog";

const zones = [
  ["Asia/Jakarta", "WIB (Asia/Jakarta)"],
  ["Asia/Makassar", "WITA (Asia/Makassar)"],
  ["Asia/Jayapura", "WIT (Asia/Jayapura)"],
] as const;

function LocationForm({ location, onClose, onSaved }: Readonly<{ location: Location | null; onClose: () => void; onSaved: () => void }>) {
  return (
    <FormDialog
      onClose={onClose}
      onSaved={onSaved}
      read={(data) => ({
        ...(location ? {} : { code: formText(data, "code").toUpperCase() }),
        name: formText(data, "name"),
        address: formText(data, "address"),
        timezone: formText(data, "timezone"),
        contact: formText(data, "contact"),
        arrivalInstructions: formText(data, "arrivalInstructions"),
        allowMultiServiceTickets: data.get("allowMultiServiceTickets") === "on",
        displayRecentLimit: formNumber(data, "displayRecentLimit"),
        status: (formText(data, "status") || "ACTIVE") as RecordStatus,
      })}
      submitLabel={location ? "Simpan perubahan" : "Tambah lokasi"}
      target={location ? { method: "PUT", path: `/api/v1/admin/locations/${location.id}` } : { method: "POST", path: "/api/v1/admin/locations" }}
      title={location ? `Ubah ${location.name}` : "Tambah lokasi"}
    >
      {(errors) => (
        <>
          {!location && <TextField autoCapitalize="characters" error={errors.code} help="2 sampai 12 huruf kapital atau angka. Dipakai di alamat halaman dan tidak dapat diubah." label="Kode" maxLength={12} name="code" />}
          <TextField defaultValue={location?.name} error={errors.name} label="Nama lokasi" maxLength={120} name="name" />
          <TextArea defaultValue={location?.address} error={errors.address} label="Alamat" maxLength={300} name="address" optional rows={2} />
          <SelectField defaultValue={location?.timezone ?? "Asia/Jakarta"} error={errors.timezone} help="Menentukan jam layanan dan kapan nomor kembali ke 001. Terkunci selama masih ada tiket aktif." label="Zona waktu" name="timezone">
            {zones.map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
            {location && !zones.some(([value]) => value === location.timezone) && <option value={location.timezone}>{location.timezone}</option>}
          </SelectField>
          <TextField defaultValue={location?.contact} error={errors.contact} label="Kontak untuk pelanggan" maxLength={120} name="contact" optional />
          <TextArea defaultValue={location?.arrivalInstructions} error={errors.arrivalInstructions} help="Tampil di tiket, misalnya pintu masuk atau letak QR check-in." label="Petunjuk kedatangan" maxLength={500} name="arrivalInstructions" optional />
          <TextField defaultValue={location?.displayRecentLimit ?? 5} error={errors.displayRecentLimit} inputMode="numeric" label="Jumlah panggilan terakhir di layar umum" max={20} min={1} name="displayRecentLimit" type="number" />
          <Checkbox defaultChecked={location?.allowMultiServiceTickets} name="allowMultiServiceTickets">
            Satu nomor telepon boleh punya tiket untuk beberapa layanan berbeda di hari yang sama
          </Checkbox>
          {location && <ActiveField error={errors.status} help="Lokasi nonaktif tidak menerima pendaftaran baru." value={location.status} />}
        </>
      )}
    </FormDialog>
  );
}

export function Locations() {
  const { session, reloadLocations } = useSession();
  const { data, error, reload } = useLoad<Location[]>("/api/v1/admin/locations", internalExchange);
  const [editing, setEditing] = useState<Location | "new" | null>(null);
  const columns: Column<Location>[] = [
    { key: "name", label: "Lokasi", lead: true, cell: (row) => <span className="text-lg font-bold">{row.name}</span> },
    { key: "code", label: "Kode", cell: (row) => row.code },
    { key: "zone", label: "Zona waktu", cell: (row) => row.timezone },
    { key: "status", label: "Status", cell: (row) => recordStatusLabel[row.status] },
    {
      key: "links",
      label: "",
      cell: (row) => (
        <span className="flex flex-wrap gap-2 md:justify-end">
          <a className="inline-flex min-h-10 items-center px-2 font-bold underline underline-offset-4" href={`/display/${row.code}`} rel="noopener" target="_blank">
            Buka layar<span className="sr-only"> {row.name} di tab baru</span>
          </a>
          <Button look="secondary" onClick={() => setEditing(row)} size="small">
            Ubah<span className="sr-only"> {row.name}</span>
          </Button>
        </span>
      ),
    },
  ];
  return (
    <div className="grid gap-6">
      <PageTitle
        actions={
          session.globalScope && (
            <Button icon="plus" onClick={() => setEditing("new")}>
              Tambah lokasi
            </Button>
          )
        }
        title="Lokasi"
      />
      {error && <ErrorNotice error={error} onRetry={reload} />}
      {!data && !error && <Skeleton label="Memuat lokasi" />}
      {data?.length === 0 && (
        <Empty title="Belum ada lokasi">
          <p>Tambah lokasi pertama, lalu isi layanan, jadwal, dan loketnya.</p>
        </Empty>
      )}
      {data && data.length > 0 && <DataTable caption="Daftar lokasi" columns={columns} rowKey={(row) => row.id} rows={data} />}
      {editing && (
        <LocationForm
          location={editing === "new" ? null : editing}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            reload();
            void reloadLocations();
          }}
        />
      )}
    </div>
  );
}
