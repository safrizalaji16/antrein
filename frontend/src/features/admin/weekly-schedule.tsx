"use client";

import { useState, type FormEvent } from "react";

import { Button } from "@/src/components/button";
import { Checkbox } from "@/src/components/field";
import { ErrorNotice, Notice } from "@/src/components/notice";
import { Skeleton } from "@/src/components/states";
import { useAction, useLoad } from "@/src/lib/api/hooks";
import type { Schedule, ScheduleDay, Service } from "@/src/lib/api/types";
import { internalExchange, internalRequest } from "@/src/lib/auth/client";
import { weekdays } from "@/src/lib/labels";

const input = "min-h-11 w-full rounded-control border-2 border-edge bg-paper px-2 py-1.5 disabled:border-rule disabled:bg-desk disabled:text-ink-soft";

type Row = { open: boolean; startTime: string; endTime: string; capacity: string };

function toRows(days: ScheduleDay[]): Row[] {
  return weekdays.map((_, index) => {
    const day = days.find((item) => item.weekday === index + 1);
    return { open: Boolean(day), startTime: day?.startTime ?? "08:00", endTime: day?.endTime ?? "16:00", capacity: day?.capacity ? String(day.capacity) : "" };
  });
}

function Editor({ service, days, onSaved }: Readonly<{ service: Service; days: ScheduleDay[]; onSaved: () => void }>) {
  const [rows, setRows] = useState(() => toRows(days));
  const [saved, setSaved] = useState(false);
  const save = useAction(
    (body: Schedule) => internalRequest<Schedule>(`/api/v1/admin/services/${service.id}/schedule`, { method: "PUT", body }),
    () => {
      setSaved(true);
      onSaved();
    },
  );
  const change = (index: number, patch: Partial<Row>) => {
    setSaved(false);
    setRows((current) => current.map((row, position) => (position === index ? { ...row, ...patch } : row)));
  };
  function submit(event: FormEvent) {
    event.preventDefault();
    void save.run({
      days: rows.flatMap((row, index) => (row.open ? [{ weekday: index + 1, startTime: row.startTime, endTime: row.endTime, capacity: row.capacity ? Number(row.capacity) : null }] : [])),
    });
  }
  const problems = Object.values(save.error?.fields ?? {});
  return (
    <form className="grid gap-4" noValidate onSubmit={submit}>
      <ul className="divide-y divide-rule rounded-sheet bg-paper px-4">
        {rows.map((row, index) => (
          <li className="grid grid-cols-2 items-center gap-x-3 gap-y-2 py-3 sm:grid-cols-[9rem_1fr_1fr_1fr] sm:gap-x-4" key={weekdays[index]}>
            <Checkbox checked={row.open} className="col-span-2 sm:col-span-1" onChange={(event) => change(index, { open: event.target.checked })}>
              <strong>{weekdays[index]}</strong>
            </Checkbox>
            {row.open ? (
              <>
                <label className="grid min-w-0 gap-0.5">
                  <span className="text-base">Mulai</span>
                  <input className={input} onChange={(event) => change(index, { startTime: event.target.value })} type="time" value={row.startTime} />
                </label>
                <label className="grid min-w-0 gap-0.5">
                  <span className="text-base">Selesai</span>
                  <input className={input} onChange={(event) => change(index, { endTime: event.target.value })} type="time" value={row.endTime} />
                </label>
                <label className="col-span-2 grid gap-0.5 sm:col-span-1">
                  <span className="text-base">Kuota khusus</span>
                  <input className={input} inputMode="numeric" min={1} onChange={(event) => change(index, { capacity: event.target.value })} placeholder={String(service.dailyCapacity)} type="number" value={row.capacity} />
                </label>
              </>
            ) : (
              <p className="col-span-2 sm:col-span-3">Tutup</p>
            )}
          </li>
        ))}
      </ul>
      {save.error && (
        <>
          <ErrorNotice error={save.error} />
          {problems.length > 0 && (
            <ul className="list-disc pl-6 font-bold text-alert">
              {problems.map((problem) => (
                <li key={problem}>{problem}</li>
              ))}
            </ul>
          )}
        </>
      )}
      {saved && (
        <Notice live tone="success">
          <p className="font-bold">Jam mingguan disimpan. Tiket yang sudah terbit tidak berubah.</p>
        </Notice>
      )}
      <Button className="justify-self-start" pending={save.pending} pendingLabel="Menyimpan" type="submit">
        Simpan jam mingguan
      </Button>
    </form>
  );
}

export function WeeklySchedule({ service, onSaved }: Readonly<{ service: Service; onSaved: () => void }>) {
  const { data, error, reload } = useLoad<Schedule>(`/api/v1/admin/services/${service.id}/schedule`, internalExchange);
  if (error && !data) return <ErrorNotice error={error} onRetry={reload} />;
  if (!data) return <Skeleton label="Memuat jam layanan" rows={4} />;
  return <Editor days={data.days} onSaved={onSaved} service={service} />;
}
