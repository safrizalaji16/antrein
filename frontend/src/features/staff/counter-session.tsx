"use client";

import { useState, type FormEvent } from "react";

import { Button } from "@/src/components/button";
import { SelectField } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { Empty, PageTitle, Skeleton } from "@/src/components/states";
import { catalogPath } from "@/src/lib/api/early";
import { useAction, useLoad } from "@/src/lib/api/hooks";
import type { Counter, CounterSession } from "@/src/lib/api/types";
import { internalExchange, internalRequest } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { cx } from "@/src/lib/cx";

/** Choosing a counter is the only way to start calling numbers. */
export function OpenCounter({ onOpened }: Readonly<{ onOpened: () => void }>) {
  const { location } = useSession();
  const id = location?.id ?? "";
  const counters = useLoad<Counter[]>(`/api/v1/staff/counters?locationId=${id}`, internalExchange);
  const services = useServiceNames(id);
  const [chosen, setChosen] = useState<string | null>(null);
  const open = useAction(
    (body: { counterId: string; serviceId: string | null }) => internalRequest<CounterSession>("/api/v1/staff/counter-sessions", { method: "POST", body }),
    onOpened,
  );
  const active = counters.data?.filter((counter) => counter.status === "ACTIVE") ?? [];
  const selected = active.find((counter) => counter.id === chosen && !counter.session) ?? null;

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const serviceId = new FormData(event.currentTarget).get("serviceId") as string | null;
    if (selected) void open.run({ counterId: selected.id, serviceId: serviceId || null });
  }

  return (
    <div className="grid max-w-3xl gap-6">
      <PageTitle title="Buka loket">
        <p>Pilih loket yang Anda tempati di {location?.name}. Satu loket hanya dapat dipakai satu petugas.</p>
      </PageTitle>
      {counters.error && !counters.data && <ErrorNotice error={counters.error} onRetry={counters.reload} />}
      {!counters.data && !counters.error && <Skeleton label="Memuat loket" />}
      {counters.data && active.length === 0 && (
        <Empty title="Belum ada loket aktif di lokasi ini">
          <p>Minta Administrator menambahkan atau mengaktifkan loket.</p>
        </Empty>
      )}
      {active.length > 0 && (
        <form className="grid gap-6" onSubmit={submit}>
          <fieldset className="grid gap-3">
            <legend className="mb-3 text-xl font-bold">Loket</legend>
            <div className="grid gap-3 sm:grid-cols-2">
              {active.map((counter) => {
                const busy = Boolean(counter.session) || counter.serviceIds.length === 0;
                return (
                  <label
                    className={cx(
                      "flex items-center gap-4 rounded-control border-2 border-edge bg-paper px-4 py-3 has-checked:border-ink has-checked:bg-blue has-focus-visible:outline-3 has-focus-visible:outline-offset-3 has-focus-visible:outline-ink",
                      busy ? "cursor-not-allowed text-ink-soft" : "cursor-pointer",
                    )}
                    key={counter.id}
                  >
                    <input checked={counter.id === selected?.id} className="size-5 shrink-0 accent-ink" disabled={busy} name="counter" onChange={() => setChosen(counter.id)} type="radio" value={counter.id} />
                    <span className="font-number text-5xl leading-none font-bold">{counter.number}</span>
                    <span className="grid min-w-0">
                      <span className="font-bold">{counter.name}</span>
                      <span className="text-base">
                        {counter.session ? `Dipakai ${counter.session.officerName}` : counter.serviceIds.length === 0 ? "Belum punya layanan" : counter.serviceIds.map((service) => services[service] ?? "Layanan").join(", ")}
                      </span>
                    </span>
                  </label>
                );
              })}
            </div>
          </fieldset>
          {selected && selected.serviceIds.length > 1 && (
            <SelectField className="max-w-md" defaultValue="" help="Batasi bila loket ini hanya melayani satu layanan hari ini." key={selected.id} label="Layanan yang dipanggil" name="serviceId">
              <option value="">Semua layanan loket ini</option>
              {selected.serviceIds.map((service) => (
                <option key={service} value={service}>
                  {services[service] ?? "Layanan"}
                </option>
              ))}
            </SelectField>
          )}
          <ErrorNotice error={open.error} onRetry={open.error?.code === "COUNTER_SESSION_ACTIVE" ? counters.reload : undefined} />
          <Button className="justify-self-start" disabled={!selected} pending={open.pending} pendingLabel="Membuka loket" size="large" type="submit">
            {selected ? `Buka loket ${selected.number}` : "Pilih loket"}
          </Button>
        </form>
      )}
    </div>
  );
}

/** Service names by ID from the public catalog of the selected location. */
export function useServiceNames(locationId: string) {
  const { locations } = useSession();
  const code = locations.find((item) => item.id === locationId)?.code;
  const { data } = useLoad<{ services: { id: string; name: string }[] }>(code ? catalogPath(code) : null);
  return Object.fromEntries(data?.services.map((service) => [service.id, service.name]) ?? []);
}
