import type { ReactNode } from "react";

import { cx } from "@/src/lib/cx";

export type Column<Row> = { key: string; label: string; cell: (row: Row) => ReactNode; numeric?: boolean; /** Shown without its label on small screens. */ lead?: boolean };

/**
 * A table that stacks into labelled rows on narrow screens. Explicit roles keep
 * the table semantics when CSS changes the display of its elements.
 */
export function DataTable<Row>({ caption, columns, rows, rowKey }: Readonly<{ caption: string; columns: Column<Row>[]; rows: Row[]; rowKey: (row: Row) => string }>) {
  return (
    <table className="block w-full rounded-sheet bg-paper md:table md:border-separate md:border-spacing-0" role="table">
      <caption className="sr-only">{caption}</caption>
      <thead className="sr-only md:not-sr-only md:table-header-group" role="rowgroup">
        <tr role="row">
          {columns.map((column) => (
            <th className={cx("border-b-2 border-ink px-4 py-3 align-bottom font-bold", column.numeric ? "text-right" : "text-left")} key={column.key} role="columnheader" scope="col">
              {column.label}
            </th>
          ))}
        </tr>
      </thead>
      <tbody className="block md:table-row-group" role="rowgroup">
        {rows.map((row) => (
          <tr className="grid gap-1 border-b border-rule px-4 py-4 last:border-b-0 md:table-row md:p-0" key={rowKey(row)} role="row">
            {columns.map((column) => (
              <td
                className={cx(
                  "min-w-0 md:table-cell md:border-b md:border-rule md:px-4 md:py-3 md:align-middle",
                  column.lead ? "block pb-1" : "flex items-baseline justify-between gap-4 text-right md:text-left",
                  column.numeric && "tabular-nums md:text-right",
                )}
                key={column.key}
                role="cell"
              >
                {!column.lead && column.label && <span className="max-w-1/2 shrink-0 text-left text-ink-soft md:hidden">{column.label}</span>}
                <span className="min-w-0 break-words">{column.cell(row)}</span>
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
