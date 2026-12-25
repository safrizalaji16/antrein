"use client";

import Link from "next/link";

import { Icon } from "@/src/components/icons";
import { ErrorNotice } from "@/src/components/notice";
import { Empty, Skeleton } from "@/src/components/states";
import { useLoad } from "@/src/lib/api/hooks";
import type { PublicLocation } from "@/src/lib/api/types";

export function LocationPicker() {
  const { data, error, reload } = useLoad<PublicLocation[]>("/api/v1/locations");
  if (error && !data) return <ErrorNotice error={error} onRetry={reload} />;
  if (!data) return <Skeleton label="Memuat lokasi" rows={2} />;
  if (data.length === 0) {
    return (
      <Empty title="Belum ada lokasi yang menerima antrean">
        <p>Coba lagi nanti, atau daftar langsung kepada petugas di tempat layanan.</p>
      </Empty>
    );
  }
  return (
    <ul className="grid gap-3">
      {data.map((location) => (
        <li key={location.code}>
          <Link
            className="flex items-center justify-between gap-4 rounded-sheet bg-paper px-5 py-4 no-underline outline-2 outline-transparent transition-[outline-color] hover:outline-ink"
            href={`/locations/${encodeURIComponent(location.code)}/services`}
          >
            <span className="grid min-w-0 gap-0.5">
              <span className="text-xl font-bold">{location.name}</span>
              {location.address && <span className="text-ink-soft">{location.address}</span>}
            </span>
            <Icon className="size-6 rotate-180" name="back" />
          </Link>
        </li>
      ))}
    </ul>
  );
}
