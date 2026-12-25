"use client";

import { useRouter } from "next/navigation";
import { useEffect, useRef, useState, type FormEvent } from "react";

import { Button, ButtonLink, linkClass } from "@/src/components/button";
import { Checkbox, FieldError, focusFirstInvalid, TextField } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { readServiceFields, ServiceFields } from "@/src/components/service-fields";
import { Skeleton } from "@/src/components/states";
import { publicRequest } from "@/src/lib/api/client";
import { catalogPath } from "@/src/lib/api/early";
import { useAction, useLoad } from "@/src/lib/api/hooks";
import type { BookingInput, Catalog, CatalogService, DateAvailability, IssuedTicket } from "@/src/lib/api/types";
import { formText, useFieldErrors } from "@/src/lib/form";
import { formatClock, formatDate, formatDateShort, formatNumber } from "@/src/lib/format";
import { dateStateLabel } from "@/src/lib/labels";

import { DraftSlip } from "./draft-slip";


/** Conflicts that mean the chosen date is no longer possible. */
const dateConflicts = new Set(["QUEUE_CAPACITY_FULL", "REGISTRATION_CLOSED", "SERVICE_CLOSED", "OUTSIDE_BOOKING_WINDOW"]);

function DateChoice({ day, timezone, checked, onChange, invalid }: Readonly<{ day: DateAvailability; timezone: string; checked: boolean; onChange: () => void; invalid: boolean }>) {
  const open = day.state === "OPEN";
  return (
    <label className="grid min-h-16 cursor-pointer content-center gap-0.5 rounded-control border-2 border-edge bg-paper px-3 py-2 has-checked:border-ink has-checked:bg-blue has-disabled:cursor-not-allowed has-disabled:border-rule has-disabled:bg-desk has-disabled:text-ink-soft has-focus-visible:outline-3 has-focus-visible:outline-offset-3 has-focus-visible:outline-ink">
      <span className="flex items-center gap-2 font-bold">
        <input aria-invalid={invalid || undefined} checked={checked} className="size-5 accent-ink" disabled={!open} name="visitDate" onChange={onChange} type="radio" value={day.date} />
        {formatDateShort(day.date)}
      </span>
      <span className="text-base">
        {open && day.startAt && day.endAt ? `${formatClock(day.startAt, timezone)} sampai ${formatClock(day.endAt, timezone)}, sisa ${formatNumber(day.remaining)}` : (day.note ?? dateStateLabel[day.state])}
      </span>
    </label>
  );
}

function Form({ catalog, service, onStale }: Readonly<{ catalog: Catalog; service: CatalogService; onStale: () => void }>) {
  const router = useRouter();
  const form = useRef<HTMLFormElement>(null);
  const { location } = catalog;
  const [chosen, setChosen] = useState<string | null>(null);
  const firstOpen = service.dates.find((day) => day.state === "OPEN")?.date ?? null;
  const visitDate = service.dates.some((day) => day.date === chosen && day.state === "OPEN") ? chosen : firstOpen;

  const book = useAction(
    (input: BookingInput, key) => publicRequest<IssuedTicket>("/api/v1/queues", { method: "POST", body: input, idempotencyKey: key }),
    ({ publicId }) => router.replace(`/q/${publicId}`),
  );
  const { errors, check, onInput } = useFieldErrors(book.error);
  const conflict = book.error && dateConflicts.has(book.error.code) ? book.error.message : undefined;
  const dateError = errors.visitDate ?? conflict;

  useEffect(() => {
    if (!book.error) return;
    if (dateConflicts.has(book.error.code)) onStale();
    focusFirstInvalid(form.current);
  }, [book.error, onStale]);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const problems: Record<string, string> = {};
    if (!visitDate) problems.visitDate = "Pilih tanggal kunjungan.";
    if (formText(data, "fullName").length < 2) problems.fullName = "Isi nama Anda, minimal 2 huruf.";
    if (formText(data, "phone").replace(/\D/g, "").length < 9) problems.phone = "Isi nomor telepon yang lengkap.";
    for (const field of service.fields) {
      if (field.required && !data.get(`fields.${field.key}`)) problems[`fields.${field.key}`] = "Pertanyaan ini wajib dijawab.";
    }
    if (data.get("consent") !== "on") problems.consent = "Centang persetujuan untuk melanjutkan.";
    if (!check(problems) || !visitDate) {
      focusFirstInvalid(form.current);
      return;
    }
    void book.run({
      serviceId: service.id,
      visitDate,
      fullName: formText(data, "fullName"),
      phone: formText(data, "phone"),
      fields: readServiceFields(service.fields, data),
      consent: true,
      consentVersion: catalog.consentVersion,
    });
  }

  return (
    <div className="flex items-start justify-between gap-16">
      <div className="grid w-full max-w-xl gap-6">
        <div className="grid gap-2">
          <ButtonLink className="-ml-3 justify-self-start" href={`/locations/${encodeURIComponent(location.code)}/services`} icon="back" look="quiet" size="small">
            Ganti layanan
          </ButtonLink>
          <h1 className="text-3xl font-extrabold tracking-tight sm:text-4xl">Isi data kunjungan</h1>
          <p>
            {service.name} di {location.name}.
          </p>
        </div>
        <form className="grid gap-7" noValidate onInput={onInput} onSubmit={submit} ref={form}>
          <fieldset aria-describedby={dateError ? "tanggal-error" : undefined} className="grid gap-3">
            <legend className="mb-3 text-xl font-bold">Tanggal kunjungan</legend>
            <div className="grid gap-2 sm:grid-cols-2">
              {service.dates.map((day) => (
                <DateChoice checked={day.date === visitDate} day={day} invalid={Boolean(dateError)} key={day.date} onChange={() => setChosen(day.date)} timezone={location.timezone} />
              ))}
            </div>
            <FieldError error={dateError} id="tanggal" />
          </fieldset>
          <fieldset className="grid gap-5">
            <legend className="mb-3 text-xl font-bold">Data Anda</legend>
            <TextField autoComplete="name" error={errors.fullName} label="Nama lengkap" maxLength={80} name="fullName" required />
            <TextField autoComplete="tel" error={errors.phone} help="Contoh: 0812 3456 7890. Dipakai petugas untuk mencocokkan tiket, tidak ditampilkan di layar umum." inputMode="tel" label="Nomor telepon" maxLength={24} name="phone" required type="tel" />
            <ServiceFields errors={errors} fields={service.fields} />
          </fieldset>
          <div className="grid gap-3 rounded-sheet bg-paper px-5 py-4">
            <p>
              Nama dan nomor telepon dipakai untuk menerbitkan tiket, memanggil Anda, dan mencegah tiket ganda. Data dihapus paling lambat 90 hari setelah tiket selesai. Baca{" "}
              <a className={linkClass} href="/privacy" rel="noopener" target="_blank">
                kebijakan privasi
              </a>{" "}
              dan{" "}
              <a className={linkClass} href="/terms" rel="noopener" target="_blank">
                ketentuan layanan
              </a>{" "}
              (terbuka di tab baru).
            </p>
            <Checkbox error={errors.consent} name="consent" required>
              Saya berusia 18 tahun atau lebih dan menyetujui ketentuan layanan serta penggunaan data di atas.
            </Checkbox>
          </div>
          {!conflict && <ErrorNotice error={book.error} />}
          <Button className="w-full sm:w-fit" pending={book.pending} pendingLabel="Mengambil nomor" size="large" type="submit">
            Ambil nomor antrean
          </Button>
        </form>
      </div>
      <DraftSlip date={visitDate ? formatDate(visitDate) : undefined} location={location.name} service={service.name} />
    </div>
  );
}

export function BookingForm({ code, serviceId }: Readonly<{ code: string; serviceId: string }>) {
  const { data, error, reload } = useLoad<Catalog>(code ? catalogPath(code) : null);
  if (code && !data && !error) return <Skeleton className="max-w-xl" label="Memuat formulir" rows={5} />;
  const service = data?.services.find((item) => item.id === serviceId);
  if (data && service) return <Form catalog={data} onStale={reload} service={service} />;
  return (
    <div className="grid max-w-xl gap-4">
      <h1 className="text-3xl font-bold">{error ? "Formulir tidak dapat dibuka" : "Pilih layanan terlebih dahulu"}</h1>
      {error ? <ErrorNotice error={error} onRetry={error.status === 404 ? undefined : reload} /> : <p>Layanan yang Anda buka tidak tersedia. Mulai lagi dari pemilihan lokasi.</p>}
      <ButtonLink className="justify-self-start" href="/">
        Pilih lokasi
      </ButtonLink>
    </div>
  );
}
