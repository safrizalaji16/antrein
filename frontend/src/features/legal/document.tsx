import type { ReactNode } from "react";

/** Shared layout of the notice pages: one readable column with real headings. */
export function LegalDocument({ title, intro, children }: Readonly<{ title: string; intro: string; children: ReactNode }>) {
  return (
    <article className="grid max-w-prose gap-7">
      <header className="grid gap-3">
        <h1 className="text-3xl font-extrabold tracking-tight sm:text-4xl">{title}</h1>
        <p className="text-lg">{intro}</p>
      </header>
      {children}
    </article>
  );
}

export function LegalSection({ title, children }: Readonly<{ title: string; children: ReactNode }>) {
  return (
    <section className="grid gap-2">
      <h2 className="text-xl font-bold">{title}</h2>
      {children}
    </section>
  );
}

export const listClass = "grid list-disc gap-1.5 pl-6 marker:text-ink-soft";
