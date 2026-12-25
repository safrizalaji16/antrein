import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { AppShell } from "@/src/components/app-shell";

describe("AppShell", () => {
  it("frames customer pages with landmarks, a skip link and the legal links", () => {
    render(
      <AppShell>
        <p>Konten utama</p>
      </AppShell>,
    );

    expect(screen.getByRole("banner")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Antrein" })).toHaveAttribute("href", "/");
    expect(screen.getByRole("main")).toHaveTextContent("Konten utama");
    expect(screen.getByRole("link", { name: "Lewati ke isi halaman" })).toHaveAttribute("href", `#${screen.getByRole("main").id}`);
    expect(screen.getByRole("contentinfo")).toContainElement(screen.getByRole("navigation", { name: "Informasi" }));
    expect(screen.getByRole("link", { name: "Kebijakan privasi" })).toHaveAttribute("href", "/privacy");
    expect(screen.getByRole("link", { name: "Masuk petugas" })).toHaveAttribute("href", "/staff/login");
  });
});
