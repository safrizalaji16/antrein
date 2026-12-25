import { book, expect, mutate, openCounter, test, steady } from "./support";

type Shown = { title: string; body: string };

test("pemberitahuan muncul setelah diizinkan, tanpa nomor atau nama", async ({ open, place, playwright, baseURL }) => {
  const customer = await open({ permissions: ["notifications"] });
  // Records what the browser is asked to show; the notification itself stays real.
  await customer.addInitScript(() => {
    const shown: Shown[] = [];
    const Real = window.Notification;
    window.Notification = class extends Real {
      constructor(title: string, options?: NotificationOptions) {
        super(title, options);
        shown.push({ title, body: options?.body ?? "" });
      }
    };
    Object.assign(window, { shown });
  });
  const number = await book(customer, place);
  await customer.getByRole("button", { name: "Aktifkan pemberitahuan" }).click();
  await expect(customer.getByRole("button", { name: "Matikan pemberitahuan" })).toBeVisible();

  const officer = await open();
  await openCounter(officer, place.officer, 1);
  const { data } = (await (await officer.request.get(`/api/v1/staff/locations/${place.id}/check-in-challenge`, steady)).json()) as { data: { challenge: string } };
  const api = await playwright.request.newContext({ baseURL, ignoreHTTPSErrors: true });
  await mutate(api, "POST", `/api/v1${new URL(customer.url()).pathname.replace("/q/", "/queues/")}/check-in`, { challenge: data.challenge });
  await expect(customer.getByText("Anda berikutnya").first()).toBeVisible();

  // The customer looks at another application while the officer calls.
  await customer.evaluate(() => Object.defineProperty(document, "visibilityState", { configurable: true, get: () => "hidden" }));
  const delivered = customer.waitForRequest((request) => request.url().endsWith("/ack") && request.postData()?.includes("DISPLAYED") === true, { timeout: 15_000 });
  await officer.getByRole("button", { name: "Panggil berikutnya" }).click();
  expect((await (await delivered).response())?.ok()).toBe(true);

  const shown = await customer.evaluate(() => (window as unknown as { shown: Shown[] }).shown);
  expect(shown.length).toBeGreaterThan(0);
  for (const { title, body } of shown) {
    expect(title).toBe("Antrein");
    expect(body).toMatch(/Buka tiket digital\.$/);
    expect(body).not.toContain(number);
    expect(body).not.toContain("Pelanggan");
  }
  await api.dispose();
});

test("tiket tetap berfungsi saat pemberitahuan ditolak", async ({ open, place }) => {
  const customer = await open({ permissions: [] });
  await customer.addInitScript(() => Object.defineProperty(Notification, "permission", { get: () => "denied" }));
  await book(customer, place);
  await expect(customer.getByText("Pemberitahuan diblokir di browser ini.")).toBeVisible();
  await expect(customer.getByRole("button", { name: "Aktifkan pemberitahuan" })).toBeHidden();
  await expect(customer.getByRole("button", { name: "Batalkan tiket" })).toBeEnabled();
});
