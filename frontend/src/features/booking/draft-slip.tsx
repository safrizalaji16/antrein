import { cx } from "@/src/lib/cx";

/**
 * The slip being filled in. Each booking step completes one line, so people
 * see what they are about to receive. It repeats the page, hence aria-hidden.
 */
export function DraftSlip({ location, service, date }: Readonly<{ location?: string; service?: string; date?: string }>) {
  const lines = [
    ["Lokasi", location],
    ["Layanan", service],
    ["Tanggal", date],
  ] as const;
  return (
    <div aria-hidden="true" className="slip hidden w-72 shrink-0 self-start lg:block xl:w-80">
      <div className="px-6 pt-6 pb-5">
        <p className="text-base text-ink-soft">Nomor antrean</p>
        <p className="font-number text-8xl leading-none font-bold text-ink/15">000</p>
      </div>
      <dl className="slip-fold grid gap-4 px-6 pt-5 pb-7">
        {lines.map(([label, value]) => (
          <div className="grid gap-0.5" key={label}>
            <dt className="text-base text-ink-soft">{label}</dt>
            <dd className={cx("min-h-7 font-bold", !value && "slip-blank")}>{value}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}
