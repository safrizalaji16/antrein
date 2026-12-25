import Link from "next/link";
import type { ReactNode } from "react";

import { Wordmark } from "./wordmark";

export function SkipLink() {
  return (
    <a className="sr-only z-50 rounded-control bg-ink px-4 py-3 font-bold text-white focus:not-sr-only focus:fixed focus:top-3 focus:left-3" href="#konten">
      Lewati ke isi halaman
    </a>
  );
}

/** Frame of the customer pages: nothing competes with the ticket. */
export function AppShell({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <div className="flex min-h-dvh flex-col">
      <SkipLink />
      <header className="mx-auto w-full max-w-5xl px-4 pt-3 sm:px-6">
        <Wordmark />
      </header>
      <main className="mx-auto w-full max-w-5xl min-w-0 flex-1 px-4 pt-4 pb-14 sm:px-6 sm:pt-8" id="konten">
        {children}
      </main>
      <footer className="border-t border-rule">
        <nav aria-label="Informasi" className="mx-auto w-full max-w-5xl px-4 py-4 sm:px-6">
          <ul className="flex flex-wrap gap-x-6 text-base">
            {[
              { href: "/privacy", label: "Kebijakan privasi" },
              { href: "/terms", label: "Ketentuan layanan" },
              { href: "/staff/login", label: "Masuk petugas" },
            ].map((item) => (
              <li key={item.href}>
                <Link className="inline-flex min-h-11 items-center underline underline-offset-4 hover:decoration-2" href={item.href}>
                  {item.label}
                </Link>
              </li>
            ))}
          </ul>
        </nav>
      </footer>
    </div>
  );
}
