import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { axis, ColumnChart } from "./column-chart";

beforeEach(() => vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} }));

describe("axis", () => {
  it.each([0, 1, 3, 4, 7, 23, 99, 100, 250, 1234])("covers %d with whole, round steps", (maximum) => {
    const { top, step } = axis(maximum);
    expect(top).toBeGreaterThanOrEqual(Math.max(1, maximum));
    expect(Number.isInteger(step)).toBe(true);
    expect(top / step).toBeLessThanOrEqual(5);
  });
});

describe("ColumnChart", () => {
  it("names every column and shows its numbers on focus", () => {
    render(
      <ColumnChart
        data={[
          { label: "7 Des", detail: "Senin, 7 Desember 2026", values: { a: 12, b: 3 } },
          { label: "8 Des", detail: "Selasa, 8 Desember 2026", values: { a: 0, b: 1 } },
        ]}
        series={[
          { key: "a", label: "Mendaftar", fill: "#000" },
          { key: "b", label: "Check-in", fill: "#fff" },
        ]}
        title="Kedatangan"
      />,
    );
    const first = screen.getByRole("img", { name: "Senin, 7 Desember 2026: 12 mendaftar, 3 check-in" });
    fireEvent.focus(first);
    expect(screen.getByText(/Senin, 7 Desember 2026:/).closest("p")).toHaveTextContent("12 mendaftar, 3 check-in");
  });
});
