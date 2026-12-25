import type { ReactNode } from "react";

import type { ApiError } from "@/src/lib/api/client";
import { cx } from "@/src/lib/cx";
import { Button } from "./button";
import { Icon, type IconName } from "./icons";

type Tone = "info" | "success" | "warning" | "error";

const tones: Record<Tone, { box: string; icon: IconName }> = {
  info: { box: "border-edge bg-paper", icon: "info" },
  success: { box: "border-ink bg-green", icon: "check" },
  warning: { box: "border-ink bg-marigold/35", icon: "warning" },
  error: { box: "border-alert bg-pink", icon: "warning" },
};

export function Notice({ tone = "info", title, children, live = false, className }: Readonly<{ tone?: Tone; title?: string; children?: ReactNode; live?: boolean; className?: string }>) {
  const { box, icon } = tones[tone];
  return (
    <div className={cx("flex gap-3 rounded-control border-l-4 px-4 py-3", box, className)} role={live ? (tone === "error" ? "alert" : "status") : undefined}>
      <Icon className="mt-0.5 size-5" name={icon} />
      <div className="grid min-w-0 gap-1">
        {title && <p className="font-bold">{title}</p>}
        {children}
      </div>
    </div>
  );
}

/** One error with what to do next; the request ID helps support find the log entry. */
export function ErrorNotice({ error, onRetry, className }: Readonly<{ error: ApiError | null; onRetry?: () => void; className?: string }>) {
  if (!error) return null;
  return (
    <Notice className={className} live tone="error">
      <p className="font-bold">{error.message}</p>
      {error.retryAfter !== null && <p>Coba lagi setelah {error.retryAfter} detik.</p>}
      {error.requestId && <p className="text-sm break-all">Kode bantuan: {error.requestId}</p>}
      {onRetry && (
        <Button className="mt-1 justify-self-start" icon="refresh" look="secondary" onClick={onRetry} size="small">
          Coba lagi
        </Button>
      )}
    </Notice>
  );
}
