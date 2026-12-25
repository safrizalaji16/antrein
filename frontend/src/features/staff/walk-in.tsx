"use client";

import { useRef, useState, type FormEvent } from "react";

import { Button } from "@/src/components/button";
import { Checkbox, focusFirstInvalid, SelectField, TextField } from "@/src/components/field";
import { ErrorNotice, Notice } from "@/src/components/notice";
import { readServiceFields, ServiceFields } from "@/src/components/service-fields";
import { Empty, PageTitle, Skeleton } from "@/src/components/states";
import { StatusBadge } from "@/src/components/status";
import { catalogPath } from "@/src/lib/api/early";
import { useAction, useLoad } from "@/src/lib/api/hooks";
import type { BookingInput, Catalog, WalkInTicket } from "@/src/lib/api/types";
import { internalRequest } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formText, useFieldErrors } from "@/src/lib/form";
import { formatNumber, formatTime } from "@/src/lib/format";
import { dateStateLabel } from "@/src/lib/labels";

import { TicketLink } from "./new-link";

function Issued({ result, timezone, onNext }: Readonly<{ result: WalkInTicket; timezone: string; onNext: () => void }>) {
  const { ticket, publicId } = result;
  return (
    <div className="grid max-w-3xl gap-6">
      <PageTitle title="Nomor sudah terbit" />
      <div className="slip">
        <div className="grid gap-6 px-6 pt-6 pb-9 sm:grid-cols-[minmax(0,1fr)_auto] sm:px-8">
          <div className="grid content-start gap-3" role="status">
            <p className="font-number text-9xl leading-[0.86] font-bold">{ticket.queueNumber}</p>
            <p>
              <StatusBadge status={ticket.status} />
            </p>
            <p>
              {ticket.status === "CHECKED_IN"
                ? `${ticket.serviceName}. Pelanggan sudah masuk antrean panggilan.`
                : `${ticket.serviceName}. Giliran masih lama, jadi pelanggan perlu check-in antara ${formatTime(ticket.checkInOpensAt, timezone)} dan ${formatTime(ticket.checkInDeadlineAt, timezone)}.`}
            </p>
            <p>
              Kode tiket <strong className="font-number text-2xl">{ticket.bookingCode}</strong>
            </p>
          </div>
          <div className="max-w-xs">
            <TicketLink number={ticket.queueNumber} publicId={publicId} />
          </div>
        </div>
      </div>
      <Button className="justify-self-start" icon="plus" onClick={onNext} size="large">
        Daftarkan berikutnya
      </Button>
    </div>
  );
}

function Form({ catalog, onIssued }: Readonly<{ catalog: Catalog; onIssued: (result: WalkInTicket) => void }>) {
  const form = useRef<HTMLFormElement>(null);
  const open = catalog.services.filter((service) => service.today.state === "OPEN");
  const [serviceId, setServiceId] = useState(open.length === 1 ? (open[0]?.id ?? "") : "");
  const service = catalog.services.find((item) => item.id === serviceId);
  const issue = useAction(
    (body: BookingInput & { checkIn: boolean }, key) => internalRequest<WalkInTicket>("/api/v1/staff/queues", { method: "POST", body, idempotencyKey: key }),
    onIssued,
  );
  const { errors, check, onInput } = useFieldErrors(issue.error);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const problems: Record<string, string> = {};
    if (!service) problems.serviceId = "Pilih layanan.";
    if (formText(data, "fullName").length < 2) problems.fullName = "Isi nama pelanggan, minimal 2 huruf.";
    if (formText(data, "phone").replace(/\D/g, "").length < 9) problems.phone = "Isi nomor telepon yang lengkap.";
    for (const field of service?.fields ?? []) {
      if (field.required && !data.get(`fields.${field.key}`)) problems[`fields.${field.key}`] = "Pertanyaan ini wajib dijawab.";
    }
    if (data.get("consent") !== "on") problems.consent = "Pelanggan harus menyetujui lebih dulu.";
    if (!check(problems) || !service) {
      focusFirstInvalid(form.current);
      return;
    }
    void issue.run({
      serviceId: service.id,
      visitDate: service.today.date,
      fullName: formText(data, "fullName"),
      phone: formText(data, "phone"),
      fields: readServiceFields(service.fields, data),
      consent: true,
      consentVersion: catalog.consentVersion,
      checkIn: true,
    });
  }

  return (
    <form className="grid max-w-xl gap-5" noValidate onInput={onInput} onSubmit={submit} ref={form}>
      <SelectField error={errors.serviceId ?? errors.visitDate} label="Layanan" name="serviceId" onChange={(event) => setServiceId(event.target.value)} value={serviceId}>
        <option value="">Pilih layanan</option>
        {catalog.services.map((item) => (
          <option disabled={item.today.state !== "OPEN"} key={item.id} value={item.id}>
            {item.name}, {item.today.state === "OPEN" ? `sisa ${formatNumber(item.today.remaining)}` : dateStateLabel[item.today.state].toLowerCase()}
          </option>
        ))}
      </SelectField>
      <TextField autoComplete="off" error={errors.fullName} label="Nama lengkap pelanggan" maxLength={80} name="fullName" />
      <TextField autoComplete="off" error={errors.phone} help="Contoh: 0812 3456 7890." inputMode="tel" label="Nomor telepon pelanggan" maxLength={24} name="phone" type="tel" />
      {service && <ServiceFields errors={errors} fields={service.fields} key={service.id} />}
      <Checkbox error={errors.consent} help="Bacakan bahwa nama dan nomor telepon dipakai untuk antrean ini dan dihapus paling lambat 90 hari setelah selesai." name="consent">
        Pelanggan berusia 18 tahun atau lebih dan sudah menyetujui ketentuan layanan serta kebijakan privasi.
      </Checkbox>
      <ErrorNotice error={issue.error} />
      <Button className="justify-self-start" pending={issue.pending} pendingLabel="Menerbitkan nomor" size="large" type="submit">
        Terbitkan nomor
      </Button>
    </form>
  );
}

export function WalkIn() {
  const { location } = useSession();
  const { data, error, reload } = useLoad<Catalog>(location ? catalogPath(location.code) : null);
  const [issued, setIssued] = useState<WalkInTicket | null>(null);
  if (issued && location) {
    return (
      <Issued
        onNext={() => {
          setIssued(null);
          reload();
        }}
        result={issued}
        timezone={location.timezone}
      />
    );
  }
  return (
    <div className="grid gap-6">
      <PageTitle title="Daftarkan di tempat">
        <p>Nomor di tempat memakai urutan dan kuota yang sama dengan pendaftaran daring, khusus untuk hari ini.</p>
      </PageTitle>
      {error && !data && <ErrorNotice error={error} onRetry={reload} />}
      {!data && !error && <Skeleton label="Memuat layanan" />}
      {data?.services.length === 0 && (
        <Empty title="Belum ada layanan aktif di lokasi ini">
          <p>Minta Administrator mengaktifkan layanan.</p>
        </Empty>
      )}
      {data && data.services.length > 0 && data.services.every((service) => service.today.state !== "OPEN") && (
        <Notice tone="warning">
          <p className="font-bold">Semua layanan hari ini sudah tutup, penuh, atau pendaftarannya ditutup.</p>
        </Notice>
      )}
      {data && data.services.length > 0 && <Form catalog={data} onIssued={setIssued} />}
    </div>
  );
}
