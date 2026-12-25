import type { ReactNode } from "react";

import { cx } from "@/src/lib/cx";

/** Holds the space of content that is still loading. */
export function Skeleton({ label = "Memuat data", rows = 3, className }: Readonly<{ label?: string; rows?: number; className?: string }>) {
  return (
    <div className={cx("grid gap-3", className)} role="status">
      <span className="sr-only">{label}</span>
      {Array.from({ length: rows }, (_, index) => (
        <div aria-hidden="true" className="h-16 animate-pulse rounded-control bg-ink/10" key={index} />
      ))}
    </div>
  );
}

export function Empty({ title, children, className }: Readonly<{ title: string; children?: ReactNode; className?: string }>) {
  return (
    <div className={cx("grid justify-items-start gap-2 rounded-sheet border-2 border-dashed border-edge px-5 py-6", className)}>
      <p className="text-lg font-bold">{title}</p>
      {children}
    </div>
  );
}

export function PageTitle({ title, children, actions }: Readonly<{ title: string; children?: ReactNode; actions?: ReactNode }>) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-3">
      <div className="grid min-w-0 gap-1">
        <h1 className="text-2xl font-bold sm:text-3xl" tabIndex={-1}>
          {title}
        </h1>
        {children && <div className="max-w-prose text-ink-soft">{children}</div>}
      </div>
      {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
    </div>
  );
}
