import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { failure, json, stubFetch } from "@/src/lib/api/testing";
import type { Catalog } from "@/src/lib/api/types";

import { BookingForm } from "./booking-form";

const replace = vi.fn();
vi.mock("next/navigation", () => ({ useRouter: () => ({ replace }) }));

const day = (date: string, state: string, remaining = 5) => ({ date, state, startAt: `${date}T01:00:00Z`, endAt: `${date}T09:00:00Z`, capacity: 10, remaining, note: null });
const catalog = {
  location: { code: "JKT", name: "Kantor Jakarta", address: "Jalan Contoh 1", timezone: "Asia/Jakarta" },
  consentVersion: "v1",
  services: [
    {
      id: "s-1",
      name: "Pembayaran",
      description: "",
      requirements: "",
      expectedDurationMinutes: 5,
      fields: [{ key: "topic", label: "Keperluan", type: "SELECT", required: true, purpose: "Menentukan loket", options: ["Tagihan", "Angsuran"] }],
      dates: [day("2026-12-07", "FULL", 0), day("2026-12-08", "OPEN"), day("2026-12-09", "OPEN")],
    },
  ],
} as unknown as Catalog;

afterEach(() => vi.unstubAllGlobals());
beforeEach(() => replace.mockClear());

async function open(answer: (attempt: number) => Response | Error) {
  let attempt = 0;
  const calls = stubFetch(({ method }) => (method === "POST" ? answer((attempt += 1)) : json({ data: catalog })));
  const user = userEvent.setup();
  render(<BookingForm code="JKT" serviceId="s-1" />);
  await screen.findByRole("heading", { name: "Isi data kunjungan" });
  return { user, posts: () => calls.filter(({ method }) => method === "POST"), calls };
}

async function fill(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText("Nama lengkap"), "Pelanggan Contoh");
  await user.type(screen.getByLabelText("Nomor telepon"), "0812 0000 0001");
  await user.selectOptions(screen.getByLabelText(/Keperluan/), "Tagihan");
  await user.click(screen.getByRole("checkbox"));
}
const submit = () => screen.getByRole("button", { name: "Ambil nomor antrean" });

describe("BookingForm", () => {
  it("offers only open dates and starts with the first one", async () => {
    await open(() => json({}));
    expect(screen.getByRole("radio", { name: /7 Des/ })).toBeDisabled();
    expect(screen.getByRole("radio", { name: /8 Des/ })).toBeChecked();
  });

  it("explains every missing answer, focuses the first and sends nothing", async () => {
    const { user, posts } = await open(() => json({}));
    await user.click(submit());
    expect(screen.getByText("Isi nama Anda, minimal 2 huruf.")).toBeInTheDocument();
    expect(screen.getByText("Pertanyaan ini wajib dijawab.")).toBeInTheDocument();
    expect(screen.getByText("Centang persetujuan untuk melanjutkan.")).toBeInTheDocument();
    await waitFor(() => expect(screen.getByLabelText("Nama lengkap")).toHaveFocus());
    await user.type(screen.getByLabelText("Nama lengkap"), "Pe");
    expect(screen.queryByText("Isi nama Anda, minimal 2 huruf.")).not.toBeInTheDocument();
    expect(posts()).toHaveLength(0);
  });

  it("retries a lost request with the same key and then opens the ticket", async () => {
    const { user, posts } = await open((attempt) => (attempt === 1 ? new TypeError("Failed to fetch") : json({ data: { publicId: "tiket-1", ticket: {} } }, { status: 201 })));
    await fill(user);
    await user.click(submit());
    await screen.findByText(/Tidak dapat terhubung/);
    await user.click(submit());
    await waitFor(() => expect(replace).toHaveBeenCalledWith("/q/tiket-1"));
    const [first, second] = posts();
    expect(second?.headers["Idempotency-Key"]).toBe(first?.headers["Idempotency-Key"]);
    expect(first?.body).toEqual({ serviceId: "s-1", visitDate: "2026-12-08", fullName: "Pelanggan Contoh", phone: "0812 0000 0001", fields: { topic: "Tagihan" }, consent: true, consentVersion: "v1" });
  });

  it("puts a full day next to the dates and reloads what is left", async () => {
    const { user, calls } = await open(() => failure(409, "QUEUE_CAPACITY_FULL"));
    await fill(user);
    await user.click(submit());
    expect(await screen.findByText("Pesan QUEUE_CAPACITY_FULL")).toHaveAttribute("id", "tanggal-error");
    await waitFor(() => expect(calls.filter(({ method }) => method === "GET")).toHaveLength(2));
  });
});
