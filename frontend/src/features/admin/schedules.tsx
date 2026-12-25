"use client";

import { useState } from "react";

import { Button } from "@/src/components/button";
import { DataTable, type Column } from "@/src/components/data-table";
import { Dialog } from "@/src/components/dialog";
import { SelectField, TextField } from "@/src/components/field";
import { ErrorNotice, Notice } from "@/src/components/notice";
import { Empty, PageTitle, Skeleton } from "@/src/components/states";
import { serverNow } from "@/src/lib/api/clock";
import { catalogPath } from "@/src/lib/api/early";
import { useAction, useLoad } from "@/src/lib/api/hooks";
import type { Catalog, CatalogService, DateAvailability, Holiday, HolidayKind, Location, Service } from "@/src/lib/api/types";
import { internalExchange, internalRequest } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formText } from "@/src/lib/form";
import { formatClock, formatDate, formatNumber, localDate } from "@/src/lib/format";
import { dateStateLabel, holidayKindLabel, reasonLabel } from "@/src/lib/labels";

import { FormDialog, formNumber } from "./form-dialog";
import { WeeklySchedule } from "./weekly-schedule";

type NamedService = { id: string; name: string };
type Saved = Holiday & { affectedTickets: number };

const reasons = ["PUBLIC_HOLIDAY", "STAFF_SHORTAGE", "FACILITY_ISSUE", "OPERATIONAL_CLOSURE", "APPROVED_CONFIGURATION_CHANGE"];

function HolidayForm({ location, services, supervisor, onClose, onSaved }: Readonly<{ location: Location; services: NamedService[]; supervisor: boolean; onClose: () => void; onSaved: (saved: Saved) => void }>) {
  const [kind, setKind] = useState<HolidayKind>("CLOSED");
  return (
    <FormDialog<Saved>
      onClose={onClose}
      onSaved={onSaved}
      read={(data) => ({
        locationId: location.id,
        serviceId: formText(data, "serviceId") || null,
        date: formText(data, "date"),
        kind,
        ...(kind === "OVERRIDE" && { startTime: formText(data, "startTime") || null, endTime: formText(data, "endTime") || null, capacity: formNumber(data, "capacity") || null }),
        publicNote: formText(data, "publicNote"),
        reason: formText(data, "reason"),
      })}
      submitLabel="Tambah pengecualian"
      target={{ method: "POST", path: "/api/v1/admin/holidays" }}
      title="Tambah pengecualian jadwal"
    >
      {(errors) => (
        <>
          <TextField defaultValue={localDate(location.timezone, serverNow())} error={errors.date} label="Tanggal" min={localDate(location.timezone, serverNow())} name="date" type="date" />
          <SelectField error={errors.serviceId} label="Berlaku untuk" name="serviceId">
            <option value="">Semua layanan di {location.name}</option>
            {services.map((service) => (
              <option key={service.id} value={service.id}>
                {service.name}
              </option>
            ))}
          </SelectField>
          <SelectField error={errors.kind} help={supervisor ? "Supervisor hanya dapat menutup atau mempersempit jadwal." : undefined} label="Perubahan" name="kind" onChange={(event) => setKind(event.target.value as HolidayKind)} value={kind}>
            {(Object.keys(holidayKindLabel) as HolidayKind[]).map((value) => (
              <option key={value} value={value}>
                {holidayKindLabel[value]}
              </option>
            ))}
          </SelectField>
          {kind === "OVERRIDE" && (
            <div className="grid gap-5 sm:grid-cols-3">
              <TextField error={errors.startTime} label="Mulai" name="startTime" optional type="time" />
              <TextField error={errors.endTime} label="Selesai" name="endTime" optional type="time" />
              <TextField error={errors.capacity} inputMode="numeric" label="Kuota" min={1} name="capacity" optional type="number" />
            </div>
          )}
          <TextField error={errors.publicNote} help="Terlihat oleh pelanggan, misalnya Libur Nasional." label="Keterangan untuk pelanggan" maxLength={120} name="publicNote" optional />
          <SelectField defaultValue="" error={errors.reason} help="Alasan tersimpan di catatan audit." label="Alasan" name="reason">
            <option value="">Pilih alasan</option>
            {reasons.map((reason) => (
              <option key={reason} value={reason}>
                {reasonLabel(reason)}
              </option>
            ))}
          </SelectField>
        </>
      )}
    </FormDialog>
  );
}

function describe(holiday: Holiday) {
  if (holiday.kind !== "OVERRIDE") return holidayKindLabel[holiday.kind];
  const hours = holiday.startTime && holiday.endTime ? `${holiday.startTime.replace(":", ".")} sampai ${holiday.endTime.replace(":", ".")}` : null;
  return [hours, holiday.capacity && `kuota ${holiday.capacity}`].filter(Boolean).join(", ");
}

function Exceptions({ location, services, supervisor, onChanged }: Readonly<{ location: Location; services: NamedService[]; supervisor: boolean; onChanged: () => void }>) {
  const { data, error, reload } = useLoad<Holiday[]>(`/api/v1/admin/holidays?locationId=${location.id}`, internalExchange);
  const [adding, setAdding] = useState(false);
  const [removing, setRemoving] = useState<Holiday | null>(null);
  const [saved, setSaved] = useState<Saved | null>(null);
  const remove = useAction(
    (id: string) => internalRequest(`/api/v1/admin/holidays/${id}`, { method: "DELETE" }),
    () => {
      setRemoving(null);
      reload();
      onChanged();
    },
  );
  const columns: Column<Holiday>[] = [
    { key: "date", label: "Tanggal", lead: true, cell: (row) => <span className="font-bold">{formatDate(row.date)}</span> },
    { key: "scope", label: "Berlaku untuk", cell: (row) => row.serviceName ?? "Semua layanan" },
    { key: "change", label: "Perubahan", cell: describe },
    { key: "note", label: "Keterangan", cell: (row) => row.publicNote || "Tanpa keterangan" },
    {
      key: "remove",
      label: "",
      cell: (row) =>
        (!supervisor || !row.createdByAdmin) && (
          <Button look="secondary" onClick={() => setRemoving(row)} size="small">
            Hapus<span className="sr-only"> pengecualian {formatDate(row.date)}</span>
          </Button>
        ),
    },
  ];
  return (
    <section aria-labelledby="pengecualian" className="grid gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 className="text-xl font-bold" id="pengecualian">
          Tanggal khusus
        </h2>
        <Button icon="plus" onClick={() => setAdding(true)} size="small">
          Tambah pengecualian
        </Button>
      </div>
      {saved && (
        <Notice live tone={saved.affectedTickets > 0 ? "warning" : "success"}>
          <p className="font-bold">
            {saved.affectedTickets > 0
              ? `Pengecualian ${formatDate(saved.date)} disimpan. Ada ${saved.affectedTickets} tiket aktif di tanggal itu yang tidak dibatalkan otomatis. Hubungi pelanggan atau batalkan dari Daftar antrean.`
              : `Pengecualian ${formatDate(saved.date)} disimpan.`}
          </p>
        </Notice>
      )}
      {error && <ErrorNotice error={error} onRetry={reload} />}
      {!data && !error && <Skeleton label="Memuat tanggal khusus" rows={2} />}
      {data?.length === 0 && (
        <Empty title="Belum ada tanggal khusus">
          <p>Tambahkan hari libur, penutupan, atau jam khusus tanpa mengubah jam mingguan.</p>
        </Empty>
      )}
      {data && data.length > 0 && <DataTable caption="Pengecualian jadwal" columns={columns} rowKey={(row) => row.id} rows={data} />}
      {adding && (
        <HolidayForm
          location={location}
          onClose={() => setAdding(false)}
          onSaved={(result) => {
            setAdding(false);
            setSaved(result);
            reload();
            onChanged();
          }}
          services={services}
          supervisor={supervisor}
        />
      )}
      {removing && (
        <Dialog onClose={() => setRemoving(null)} title="Hapus pengecualian?">
          <p>{formatDate(removing.date)} kembali memakai jam mingguan.</p>
          <ErrorNotice error={remove.error} />
          <div className="flex flex-wrap gap-3">
            <Button look="danger" onClick={() => void remove.run(removing.id)} pending={remove.pending} pendingLabel="Menghapus">
              Hapus pengecualian
            </Button>
            <Button look="secondary" onClick={() => setRemoving(null)}>
              Batal
            </Button>
          </div>
        </Dialog>
      )}
    </section>
  );
}

function Weekly({ location, onChanged }: Readonly<{ location: Location; onChanged: () => void }>) {
  const { data, error, reload } = useLoad<Service[]>(`/api/v1/admin/services?locationId=${location.id}`, internalExchange);
  const [chosen, setChosen] = useState<string | null>(null);
  const service = data?.find((item) => item.id === chosen) ?? data?.[0];
  if (error && !data) return <ErrorNotice error={error} onRetry={reload} />;
  if (!data) return <Skeleton label="Memuat layanan" />;
  if (!service) {
    return (
      <Empty title="Belum ada layanan di lokasi ini">
        <p>Tambah layanan lebih dulu di menu Layanan.</p>
      </Empty>
    );
  }
  return (
    <section aria-labelledby="mingguan" className="grid gap-4">
      <h2 className="text-xl font-bold" id="mingguan">
        Jam mingguan
      </h2>
      <SelectField className="max-w-md" label="Layanan" onChange={(event) => setChosen(event.target.value)} value={service.id}>
        {data.map((item) => (
          <option key={item.id} value={item.id}>
            {item.name}
          </option>
        ))}
      </SelectField>
      <WeeklySchedule key={service.id} onSaved={onChanged} service={service} />
    </section>
  );
}

function outcome(day: DateAvailability | undefined, timezone: string) {
  if (!day) return "Di luar masa pendaftaran";
  const hours = day.startAt && day.endAt && day.state !== "CLOSED" ? `${formatClock(day.startAt, timezone)} sampai ${formatClock(day.endAt, timezone)}, kuota ${formatNumber(day.capacity)}` : null;
  return [hours, day.state !== "OPEN" && dateStateLabel[day.state], day.note].filter(Boolean).join(". ");
}

/** The combined result of both sections, read from the same source as the customer pages. */
function Upcoming({ services, timezone }: Readonly<{ services: CatalogService[]; timezone: string }>) {
  const dates = [...new Set(services.flatMap((service) => service.dates.map((day) => day.date)))].sort();
  const columns: Column<string>[] = [
    { key: "date", label: "Tanggal", lead: true, cell: (date) => <span className="font-bold">{formatDate(date)}</span> },
    ...services.map((service): Column<string> => ({ key: service.id, label: service.name, cell: (date) => outcome(service.dates.find((day) => day.date === date), timezone) })),
  ];
  return (
    <section aria-labelledby="hasil" className="grid gap-4">
      <div>
        <h2 className="text-xl font-bold" id="hasil">
          Yang dilihat pelanggan
        </h2>
        <p>Gabungan jam mingguan dan tanggal khusus. Tanggal khusus mengalahkan jam mingguan, dan penutupan selalu menang.</p>
      </div>
      <DataTable caption="Jadwal gabungan per tanggal" columns={columns} rowKey={(date) => date} rows={dates} />
    </section>
  );
}

export function Schedules() {
  const { can, location } = useSession();
  const catalog = useLoad<Catalog>(location ? catalogPath(location.code) : null);
  if (!location) return null;
  const manager = can("schedules.manage");
  return (
    <div className="grid gap-10">
      <PageTitle title="Jadwal">
        <p>Semua jam mengikuti zona waktu {location.name}. Perubahan tidak membatalkan tiket yang sudah terbit.</p>
      </PageTitle>
      {manager && <Weekly key={location.id} location={location} onChanged={catalog.reload} />}
      <Exceptions key={`khusus-${location.id}`} location={location} onChanged={catalog.reload} services={catalog.data?.services ?? []} supervisor={!manager} />
      {catalog.data && catalog.data.services.length > 0 && <Upcoming services={catalog.data.services} timezone={location.timezone} />}
    </div>
  );
}
