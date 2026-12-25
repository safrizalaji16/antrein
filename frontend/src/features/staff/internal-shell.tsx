"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState, type ReactNode } from "react";

import { SkipLink } from "@/src/components/app-shell";
import { Icon } from "@/src/components/icons";
import { ErrorNotice } from "@/src/components/notice";
import { Empty, Skeleton } from "@/src/components/states";
import { Wordmark } from "@/src/components/wordmark";
import { useAction } from "@/src/lib/api/hooks";
import type { Permission } from "@/src/lib/api/types";
import { SessionProvider, useSession } from "@/src/lib/auth/session";
import { cx } from "@/src/lib/cx";

import { ChangePassword } from "./change-password";
import { destinations } from "./navigation";

function LocationSelect() {
  const { location, locations, selectLocation } = useSession();
  if (locations.length <= 1) return <p className="font-bold">{location?.name ?? "Belum ada lokasi"}</p>;
  return (
    <div className="grid gap-1">
      <label className="text-base text-white/80" htmlFor="lokasi-kerja">
        Lokasi
      </label>
      <select className="min-h-11 w-full rounded-control border-2 border-white/60 bg-ink px-2 font-bold text-white focus-visible:outline-white" id="lokasi-kerja" onChange={(event) => selectLocation(event.target.value)} value={location?.id}>
        {locations.map((item) => (
          <option key={item.id} value={item.id}>
            {item.name}
          </option>
        ))}
      </select>
    </div>
  );
}

/** Keeps the open page visible when the menu itself has to scroll. */
function reveal(link: HTMLAnchorElement | null) {
  link?.scrollIntoView({ block: "nearest" });
}

function Navigation({ onNavigate }: Readonly<{ onNavigate: () => void }>) {
  const pathname = usePathname();
  const { can } = useSession();
  return destinations.map((group) => {
    const items = group.items.filter((item) => item.anyOf.some(can));
    if (items.length === 0) return null;
    return (
      <div className="grid gap-0.5" key={group.heading}>
        <h2 className="px-3 pb-1 text-base text-white/80">{group.heading}</h2>
        <ul className="grid gap-0.5">
          {items.map((item) => {
            const current = pathname === item.href;
            return (
              <li key={item.href}>
                <Link
                  aria-current={current ? "page" : undefined}
                  className={cx("flex min-h-11 items-center gap-3 rounded-control px-3 font-bold no-underline focus-visible:-outline-offset-2 focus-visible:outline-white lg:min-h-10", current ? "bg-paper text-ink" : "text-white hover:bg-white/15")}
                  href={item.href}
                  onClick={onNavigate}
                  ref={current ? reveal : undefined}
                >
                  <Icon name={item.icon} />
                  {item.label}
                </Link>
              </li>
            );
          })}
        </ul>
      </div>
    );
  });
}

function Shell({ children }: Readonly<{ children: ReactNode }>) {
  const { session, logout } = useSession();
  const [open, setOpen] = useState(false);
  const [password, setPassword] = useState(false);
  const leave = useAction(logout);
  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
      <SkipLink />
      <header className="bg-ink text-white lg:sticky lg:top-0 lg:flex lg:h-dvh lg:flex-col">
        <div className="flex items-center justify-between gap-4 px-4 py-2 lg:px-5 lg:pt-5">
          <Wordmark href="/staff" light />
          <button aria-controls="menu-internal" aria-expanded={open} className="inline-flex min-h-11 items-center gap-2 rounded-control px-3 font-bold hover:bg-white/15 focus-visible:outline-white lg:hidden" onClick={() => setOpen(!open)} type="button">
            <Icon name={open ? "cross" : "menu"} />
            Menu
          </button>
        </div>
        <div className={cx("gap-5 px-4 pb-5 lg:flex lg:min-h-0 lg:grow lg:flex-col lg:px-3 lg:pt-2 lg:pb-3", open ? "grid" : "hidden")} id="menu-internal">
          <div className="px-3">
            <LocationSelect />
          </div>
          <nav aria-label="Menu petugas" className="grid content-start gap-5 lg:min-h-0 lg:grow lg:overflow-y-auto">
            <Navigation onNavigate={() => setOpen(false)} />
          </nav>
          <div className="grid gap-1 px-3 lg:border-t lg:border-white/30 lg:pt-3">
            <p className="font-bold">{session.user.name}</p>
            <p className="text-base text-white/80">{session.user.roleName}</p>
            <div className="-ml-3 flex flex-wrap">
              <button className="min-h-11 rounded-control px-3 font-bold underline underline-offset-4 hover:bg-white/15 focus-visible:outline-white" onClick={() => setPassword(true)} type="button">
                Ganti sandi
              </button>
              <button className="min-h-11 rounded-control px-3 font-bold underline underline-offset-4 hover:bg-white/15 focus-visible:outline-white" disabled={leave.pending} onClick={() => void leave.run(undefined)} type="button">
                Keluar
              </button>
            </div>
            {leave.error && <p role="alert">{leave.error.message}</p>}
          </div>
        </div>
      </header>
      <main className="mx-auto w-full max-w-7xl min-w-0 px-4 py-6 sm:px-8 sm:py-8" id="konten">
        {children}
      </main>
      {password && <ChangePassword onClose={() => setPassword(false)} />}
    </div>
  );
}

export function InternalShell({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <SessionProvider
      failure={(error, retry) => (
        <main className="mx-auto grid max-w-xl gap-4 px-4 py-10" id="konten">
          <h1 className="text-3xl font-bold">Portal petugas tidak dapat dibuka</h1>
          <ErrorNotice error={error} onRetry={retry} />
        </main>
      )}
      loading={
        <main className="mx-auto max-w-3xl px-4 py-10" id="konten">
          <Skeleton label="Memeriksa sesi" />
        </main>
      }
    >
      <Shell>{children}</Shell>
    </SessionProvider>
  );
}

/** Explains a missing permission instead of showing controls that would fail. */
export function Allowed({ anyOf, children }: Readonly<{ anyOf: Permission[]; children: ReactNode }>) {
  const { can, location } = useSession();
  if (!anyOf.some(can)) {
    return (
      <div className="grid max-w-xl gap-3">
        <h1 className="text-2xl font-bold sm:text-3xl">Halaman ini di luar izin Anda</h1>
        <p>Peran akun Anda tidak mencakup halaman ini. Pilih menu lain, atau minta Administrator menyesuaikan akses.</p>
      </div>
    );
  }
  if (!location) {
    return (
      <Empty title="Belum ada lokasi untuk akun ini">
        <p>Minta Administrator menghubungkan akun Anda ke sebuah lokasi.</p>
      </Empty>
    );
  }
  return children;
}

