import { book, catalog, expect, login, mobile, mutate, openCounter, signIn, test, walkIn } from "./support";

test("supervisor melewati, petugas memulihkan, supervisor memindahkan loket", async ({ open, place, playwright, baseURL }) => {
  const desk = await playwright.request.newContext({ baseURL, ignoreHTTPSErrors: true });
  await signIn(desk, place.colleague);
  const { today, consentVersion } = await catalog(desk, place);
  const ticket = await walkIn(desk, place, today, consentVersion);
  expect(ticket.status).toBe("CHECKED_IN");

  const [officer, colleague, supervisor, customer] = await Promise.all([open(), open(), open(), open({ viewport: mobile })]);
  await Promise.all([openCounter(officer, place.officer, 1), openCounter(colleague, place.colleague, 2), login(supervisor, place.supervisor), customer.goto(`/q/${ticket.publicId}`)]);
  await officer.getByRole("button", { name: "Panggil berikutnya" }).click();
  await expect(customer.getByText("Menuju loket 1").first()).toBeVisible();

  // The officer may not skip before three calls; the supervisor may, with a reason.
  await expect(officer.getByRole("button", { name: "Lewati", exact: true })).toHaveCount(0);
  await supervisor.goto("/staff/queues");
  const act = async (action: string, reason: string, before: () => Promise<void> = async () => undefined) => {
    await supervisor.getByRole("button", { name: `Buka tiket ${ticket.queueNumber}` }).click();
    await supervisor.getByRole("button", { name: action, exact: true }).click();
    const dialog = supervisor.getByRole("dialog", { name: `${action}: ${ticket.queueNumber}` });
    await dialog.getByRole("button", { name: action, exact: true }).click();
    await expect(dialog.getByText("Pilih alasan.")).toBeVisible();
    await before();
    await dialog.getByLabel("Alasan").selectOption({ label: reason });
    await dialog.getByRole("button", { name: action, exact: true }).click();
    await expect(supervisor.getByText(`${action}: berhasil.`)).toBeVisible();
    await supervisor.keyboard.press("Escape");
  };
  await act("Lewati", "Pelanggan sedang tidak di tempat");
  await expect(customer.getByText("Nomor Anda dilewati").first()).toBeVisible();

  await officer.getByRole("button", { name: "Panggil kembali" }).click();
  const restore = officer.getByRole("dialog");
  await restore.getByLabel("Alasan").selectOption({ label: "Pelanggan sudah kembali" });
  await restore.getByRole("button", { name: "Panggil kembali" }).click();
  await expect(customer.getByText("Menuju loket 1").first()).toBeVisible();

  await act("Pindahkan loket", "Loket tidak dapat melayani", async () => {
    await supervisor.getByLabel("Loket tujuan").selectOption({ index: 1 });
  });
  await expect(customer.getByText("Menuju loket 2").first()).toBeVisible();
  await colleague.getByRole("button", { name: "Mulai layani" }).click();
  await expect(customer.getByText("Anda sedang dilayani").first()).toBeVisible();

  await supervisor.getByRole("button", { name: `Buka tiket ${ticket.queueNumber}` }).click();
  const history = supervisor.getByRole("dialog").getByRole("list");
  for (const entry of ["Dilewati", "Dipulihkan dan dipanggil di loket 1", "Dipindahkan loket"]) await expect(history).toContainText(entry);
  await desk.dispose();
});

test("supervisor memperpanjang batas check-in dan membatalkan dengan alasan", async ({ open, place, playwright, baseURL }) => {
  // An open counter gives the ticket an estimate, and the estimate a deadline before closing time.
  const desk = await playwright.request.newContext({ baseURL, ignoreHTTPSErrors: true });
  await signIn(desk, place.officer);
  await mutate(desk, "POST", "/api/v1/staff/counter-sessions", { counterId: place.counters[0]!.id, serviceId: null });
  const [customer, supervisor] = await Promise.all([open({ viewport: mobile }), open()]);
  const number = await book(customer, place);
  await login(supervisor, place.supervisor);
  await supervisor.goto("/staff/queues");
  await supervisor.getByRole("button", { name: `Buka tiket ${number}` }).click();
  await supervisor.getByRole("button", { name: "Perpanjang batas check-in" }).click();
  const extension = supervisor.getByRole("dialog", { name: `Perpanjang batas check-in: ${number}` });
  await extension.getByLabel(/Tambahan waktu/).fill("10");
  await extension.getByLabel("Alasan").selectOption({ label: "Pelanggan melapor terlambat" });
  await extension.getByRole("button", { name: "Perpanjang batas check-in" }).click();
  await expect(supervisor.getByText("Perpanjang batas check-in: berhasil.")).toBeVisible();
  // One extension is all the policy allows.
  await expect(supervisor.getByRole("button", { name: "Batalkan tiket" })).toBeVisible();
  await expect(supervisor.getByRole("button", { name: "Perpanjang batas check-in" })).toHaveCount(0);

  await supervisor.getByRole("button", { name: "Batalkan tiket" }).click();
  const dialog = supervisor.getByRole("dialog", { name: `Batalkan tiket: ${number}` });
  await dialog.getByLabel("Alasan").selectOption({ label: "Pelanggan meminta dan sudah dikonfirmasi" });
  await dialog.getByRole("button", { name: "Batalkan tiket" }).click();
  await expect(customer.getByText("Tiket dibatalkan").first()).toBeVisible();
  await desk.dispose();
});
