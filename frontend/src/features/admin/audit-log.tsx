"use client";

import { useState, type FormEvent } from "react";

import { Button } from "@/src/components/button";
import { SelectField, TextField } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { Empty, PageTitle, Skeleton } from "@/src/components/states";
import { usePages } from "@/src/lib/api/hooks";
import type { AuditRecord, Location } from "@/src/lib/api/types";
import { internalExchange } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formText } from "@/src/lib/form";
import { addDays, formatDateTime, startOfDay } from "@/src/lib/format";
import { reasonLabel } from "@/src/lib/labels";

const actions: Record<string, string> = {
  "auth.login_succeeded": "Berhasil masuk",
  "auth.login_failed": "Gagal masuk",
  "auth.session_revoked": "Sesi ditutup",
  "queue.registered": "Tiket diterbitkan",
  "queue.checked_in": "Pelanggan check-in",
  "queue.check_in_assisted": "Check-in dibantu petugas",
  "queue.called": "Nomor dipanggil",
  "queue.recalled": "Nomor dipanggil ulang",
  "queue.serving_started": "Mulai melayani",
  "queue.completed": "Layanan selesai",
  "queue.skipped": "Nomor dilewati",
  "queue.restored": "Nomor dipulihkan",
  "queue.reassigned": "Tiket dipindahkan loket",
  "queue.cancelled": "Tiket dibatalkan",
  "queue.no_show": "Ditandai tidak hadir",
  "queue.expired": "Tiket kedaluwarsa",
  "queue.deadline_extended": "Batas check-in diperpanjang",
  "queue.capability_rotated": "Tautan tiket diganti",
  "counter_session.opened": "Loket dibuka",
  "counter_session.closed": "Loket ditutup",
  "report.exported": "Laporan diunduh",
  "outbox.redriven": "Pengiriman diulang",
  "organization.updated": "Organisasi diubah",
  "location.updated": "Lokasi diubah",
  "location.status_changed": "Status lokasi diubah",
  "service.updated": "Layanan diubah",
  "service.status_changed": "Status layanan diubah",
  "capacity.updated": "Kuota diubah",
  "schedule.updated": "Jam mingguan diubah",
  "holiday.updated": "Tanggal khusus diubah",
  "check_in_policy.updated": "Aturan check-in diubah",
  "lateness_policy.updated": "Toleransi terlambat diubah",
  "counter.updated": "Loket diubah",
  "counter_service.updated": "Layanan loket diubah",
  "user.created": "Pengguna ditambahkan",
  "user.updated": "Pengguna diubah",
  "user.status_changed": "Status pengguna diubah",
  "user.role_changed": "Peran pengguna diubah",
  "user.location_changed": "Lokasi pengguna diubah",
  "user.credential_reset": "Kata sandi pengguna diatur ulang",
};

/** Reasons that only repeat what the action already says; the details still show them. */
const implied = new Set(["STAFF_ASSISTANCE", "APPROVED_CONFIGURATION_CHANGE", "ACCOUNT_ADMINISTRATION", "ACCESS_ADMINISTRATION"]);

const actorNames = { anonymous: "Tanpa sesi", customer: "Pelanggan", user: "Pengguna", system: "Sistem" };

function Values({ label, value }: Readonly<{ label: string; value: Record<string, unknown> | null }>) {
  if (!value || Object.keys(value).length === 0) return null;
  return (
    <div>
      <h3 className="font-bold">{label}</h3>
      <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 text-base">
        {Object.entries(value).map(([key, entry]) => (
          <div className="contents" key={key}>
            <dt>{key}</dt>
            <dd className="break-words">{typeof entry === "string" ? entry : JSON.stringify(entry)}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}

function List({ location }: Readonly<{ location: Location }>) {
  const { session } = useSession();
  const [filter, setFilter] = useState({ action: "", from: "", to: "" });
  const params = new URLSearchParams({ pageSize: "50" });
  // Records without a location, such as sign-ins, are visible in the global view only.
  if (!session.globalScope) params.set("locationId", location.id);
  if (filter.action) params.set("action", filter.action);
  if (filter.from) params.set("from", startOfDay(filter.from, location.timezone).toISOString());
  if (filter.to) params.set("to", startOfDay(addDays(filter.to, 1), location.timezone).toISOString());
  const { rows, error, hasMore, loadMore, loadingMore, reload } = usePages<AuditRecord>(`/api/v1/audit-logs?${params}`, internalExchange);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setFilter({ action: formText(data, "action"), from: formText(data, "from"), to: formText(data, "to") });
  }
  return (
    <div className="grid gap-6">
      <PageTitle title="Catatan audit">
        <p>Siapa melakukan apa, kapan, dan alasannya. Catatan tidak dapat diubah dan disimpan 24 bulan.</p>
      </PageTitle>
      <form className="grid items-end gap-4 sm:grid-cols-2 lg:grid-cols-[2fr_1fr_1fr_auto]" onSubmit={submit} role="search">
        <SelectField label="Kejadian" name="action">
          <option value="">Semua kejadian</option>
          {Object.entries(actions).map(([value, label]) => (
            <option key={value} value={value}>
              {label}
            </option>
          ))}
        </SelectField>
        <TextField label="Dari tanggal" name="from" type="date" />
        <TextField label="Sampai tanggal" name="to" type="date" />
        <Button icon="search" type="submit">
          Tampilkan
        </Button>
      </form>
      {error && <ErrorNotice error={error} onRetry={reload} />}
      {!rows && !error && <Skeleton label="Memuat catatan" />}
      {rows?.length === 0 && (
        <Empty title="Tidak ada catatan yang cocok">
          <p>Ubah kejadian atau rentang tanggal.</p>
        </Empty>
      )}
      {rows && rows.length > 0 && (
        <ol className="divide-y divide-rule rounded-sheet bg-paper">
          {rows.map((record) => (
            <li className="px-5 py-3" key={record.id}>
              <details>
                <summary className="grid cursor-pointer gap-x-6 gap-y-0.5 py-1 sm:grid-cols-[minmax(0,1fr)_auto]">
                  <span className="min-w-0">
                    <strong>{actions[record.action] ?? record.action}</strong>
                    {record.reason && !implied.has(record.reason) && `, ${reasonLabel(record.reason).toLowerCase()}`}
                    <span className="block text-base">{record.actorName ?? record.systemActor ?? actorNames[record.actorType]}</span>
                  </span>
                  <span className="text-base tabular-nums">{formatDateTime(record.occurredAt, location.timezone)}</span>
                </summary>
                <div className="grid gap-4 pt-3 pb-2 md:grid-cols-2">
                  <Values label="Sebelum" value={record.before} />
                  <Values label="Sesudah" value={record.after} />
                  <p className="text-base break-all md:col-span-2">
                    {record.reason && `Alasan: ${reasonLabel(record.reason)}. `}Objek {record.entityType} {record.entityId}. Permintaan {record.requestId}.{record.ipAddress && ` Alamat IP ${record.ipAddress}.`}
                  </p>
                </div>
              </details>
            </li>
          ))}
        </ol>
      )}
      {hasMore && (
        <Button className="justify-self-start" look="secondary" onClick={() => void loadMore()} pending={loadingMore} pendingLabel="Memuat">
          Tampilkan lebih banyak
        </Button>
      )}
    </div>
  );
}

export function AuditLog() {
  const { location } = useSession();
  return location && <List key={location.id} location={location} />;
}
