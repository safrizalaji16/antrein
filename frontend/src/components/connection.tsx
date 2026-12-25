"use client";

import type { LiveState } from "@/src/lib/api/live";
import { formatTime } from "@/src/lib/format";
import { Icon } from "./icons";

/** Says plainly when what is on screen may be out of date. Takes no space while healthy. */
export function ConnectionNotice({ state, timezone }: Readonly<{ state: Pick<LiveState<unknown>, "connection" | "verifiedAt">; timezone?: string }>) {
  const late = state.connection === "stale" || state.connection === "offline";
  return (
    <div role="status">
      {late && state.verifiedAt !== null && (
        <p className="mb-4 flex items-start gap-2 rounded-control border-l-4 border-ink bg-marigold/35 px-3 py-2 font-bold">
          <Icon className="mt-0.5 size-5" name="offline" />
          <span>
            {state.connection === "offline" ? "Perangkat sedang offline." : "Koneksi terputus, mencoba menyambung lagi."} Data terakhir pukul{" "}
            {formatTime(new Date(state.verifiedAt).toISOString(), timezone)}.
          </span>
        </p>
      )}
    </div>
  );
}
