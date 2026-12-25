"use client";

import { useCallback, useId, useState } from "react";

import { formatNumber } from "@/src/lib/format";

export type Series = { key: string; label: string; fill: string };
export type Datum = { label: string; detail: string; values: Record<string, number> };

/** Validated pair: distinct for colour-blind readers and at least 3:1 on white. */
export const seriesFill = { first: "#2456c4", second: "#c97a00" };

const HEIGHT = 220;
const TOP = 26;
const BOTTOM = 28;
const LEFT = 44;
/** Room for the last label, which is centred under its column. */
const RIGHT = 10;
const PLOT = HEIGHT - TOP - BOTTOM;

/** A round axis maximum with at most five steps. */
export function axis(maximum: number) {
  if (maximum <= 0) return { top: 4, step: 1 };
  const raw = maximum / 4;
  const magnitude = 10 ** Math.floor(Math.log10(raw));
  const step = Math.max(1, ([1, 2, 5, 10].find((factor) => factor * magnitude >= raw) ?? 10) * magnitude);
  return { top: Math.ceil(maximum / step) * step, step };
}

/** A column with a rounded data end and a square baseline. */
function column(x: number, width: number, value: number, top: number) {
  const height = (value / top) * PLOT;
  const radius = Math.min(4, height, width / 2);
  const y = TOP + PLOT - height;
  return `M${x} ${TOP + PLOT}V${y + radius}q0 ${-radius} ${radius} ${-radius}h${width - 2 * radius}q${radius} 0 ${radius} ${radius}V${TOP + PLOT}Z`;
}

/** Columns over ordered categories. The page always shows the same numbers in a table. */
export function ColumnChart({ title, series, data }: Readonly<{ title: string; series: Series[]; data: Datum[] }>) {
  const heading = useId();
  const [active, setActive] = useState<number | null>(null);
  const { top, step } = axis(Math.max(0, ...data.flatMap((item) => series.map(({ key }) => item.values[key] ?? 0))));
  const [available, setAvailable] = useState(560);
  // Follows the card's width, and starts at the newest column when all of them do not fit.
  const frame = useCallback((element: HTMLDivElement) => {
    const observer = new ResizeObserver(() => {
      setAvailable(element.clientWidth);
      element.scrollLeft = element.scrollWidth;
    });
    observer.observe(element);
    return () => observer.disconnect();
  }, []);
  const width = Math.max(available, LEFT + RIGHT + data.length * (series.length > 1 ? 24 : 14));
  const slot = (width - LEFT - RIGHT) / Math.max(1, data.length);
  const bar = Math.min(24, (slot * 0.7 - 2 * (series.length - 1)) / series.length);
  const group = bar * series.length + 2 * (series.length - 1);
  const every = Math.ceil(56 / slot);
  const shown = active === null ? null : data[active];
  const ticks = Array.from({ length: Math.round(top / step) + 1 }, (_, index) => index * step);

  return (
    <figure aria-labelledby={heading} className="grid gap-3 rounded-sheet bg-paper p-5">
      <figcaption className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
        <span className="text-lg font-bold" id={heading}>
          {title}
        </span>
        {series.length > 1 && (
          <span className="flex flex-wrap gap-x-5 text-base">
            {series.map((item) => (
              <span className="flex items-center gap-2" key={item.key}>
                <svg aria-hidden="true" className="size-3" viewBox="0 0 12 12">
                  <rect fill={item.fill} height="12" rx="2" width="12" />
                </svg>
                {item.label}
              </span>
            ))}
          </span>
        )}
      </figcaption>
      <p aria-live="polite" className="min-h-7 text-base">
        {shown ? (
          <>
            {shown.detail}:{" "}
            {series.map((item, index) => (
              <span key={item.key}>
                {index > 0 && ", "}
                <strong>{formatNumber(shown.values[item.key] ?? 0)}</strong> {item.label.toLowerCase()}
              </span>
            ))}
          </>
        ) : (
          <span className="text-ink-soft">Arahkan atau ketuk batang untuk melihat angkanya.</span>
        )}
      </p>
      <div className="overflow-x-auto" ref={frame}>
        <svg className="block" height={HEIGHT} onPointerLeave={() => setActive(null)} viewBox={`0 0 ${width} ${HEIGHT}`} width={width}>
          {ticks.map((tick) => {
            const y = TOP + PLOT - (tick / top) * PLOT;
            return (
              <g key={tick}>
                <line stroke={tick === 0 ? "#7380a3" : "#ccd4e5"} strokeWidth="1" x1={LEFT} x2={width - RIGHT} y1={y} y2={y} />
                <text className="fill-ink-soft" fontSize="13" textAnchor="end" x={LEFT - 8} y={y + 4}>
                  {formatNumber(tick)}
                </text>
              </g>
            );
          })}
          {data.map((item, index) => {
            const x = LEFT + index * slot;
            const name = `${item.detail}: ${series.map(({ key, label }) => `${formatNumber(item.values[key] ?? 0)} ${label.toLowerCase()}`).join(", ")}`;
            return (
              <g aria-label={name} className="outline-none" key={item.detail} onBlur={() => setActive(null)} onFocus={() => setActive(index)} onPointerDown={() => setActive(index)} onPointerEnter={() => setActive(index)} role="img" tabIndex={0}>
                <rect fill={active === index ? "#e9edf5" : "transparent"} height={PLOT + TOP} width={slot} x={x} y={0} />
                {series.map(({ key, fill }, position) => {
                  const value = item.values[key] ?? 0;
                  return value > 0 && <path d={column(x + (slot - group) / 2 + position * (bar + 2), bar, value, top)} fill={fill} key={key} />;
                })}
                {index % every === 0 && (
                  <text className="fill-ink" fontSize="13" textAnchor="middle" x={x + slot / 2} y={HEIGHT - 8}>
                    {item.label}
                  </text>
                )}
              </g>
            );
          })}
        </svg>
      </div>
    </figure>
  );
}
