import { randomBytes } from "node:crypto";
import path from "node:path";
import { test as base, expect, type APIRequestContext, type Browser, type BrowserContextOptions, type Page } from "@playwright/test";

export { expect };

export const origin = process.env.E2E_BASE_URL ?? "https://antrein.localhost";
export const adminState = path.join(__dirname, "../../frontend/test-results/admin-session.json");
export const password = "sandi-uji-sintetis";
export const mobile = { width: 320, height: 700 };

/**
 * For every request that a test sends itself. Node 24.24 discards a socket that
 * already holds bytes, and Playwright 1.62 hands over new TLS sockets while the
 * server's handshake may have arrived, so a request sometimes ends in "socket
 * hang up" before it is written. Playwright repeats only connection resets.
 */
export const steady = { maxRetries: 3 };

/** Synthetic number that no other test uses. */
export function newPhone() {
  return `0812${String(randomBytes(4).readUInt32BE() % 100_000_000).padStart(8, "0")}`;
}

/** An authenticated mutation, sent the way the browser client sends it. */
export async function mutate<T>(api: APIRequestContext, method: "POST" | "PUT", url: string, data: unknown = {}): Promise<T> {
  const token = async () => (await api.storageState()).cookies.find(({ name }) => name === "__Host-antrein-csrf")?.value;
  if (!(await token())) await api.get("/api/v1/auth/csrf", steady);
  const response = await api.fetch(url, {
    ...steady,
    method,
    data,
    headers: { Origin: origin, "Sec-Fetch-Site": "same-origin", "X-CSRF-Token": (await token()) ?? "", "Idempotency-Key": randomBytes(12).toString("hex") },
  });
  if (!response.ok()) throw new Error(`${method} ${url} answered ${response.status()}: ${await response.text()}`);
  return response.status() === 204 ? (undefined as T) : ((await response.json()) as { data: T }).data;
}

export async function signIn(api: APIRequestContext, login: string, secret = password) {
  await mutate(api, "POST", "/api/v1/auth/login", { login, password: secret });
}

export type Place = {
  id: string;
  code: string;
  name: string;
  service: { id: string; name: string; prefix: string };
  counters: { id: string; number: number; name: string }[];
  officer: string;
  colleague: string;
  supervisor: string;
};

/**
 * A location of its own for every test: one service that is open all day, two
 * counters, two officers and a supervisor. Tests never share a queue.
 */
async function createPlace(api: APIRequestContext): Promise<Place> {
  const mark = randomBytes(4).toString("hex");
  const code = `E${mark.toUpperCase()}`;
  const name = `Lokasi Uji ${mark}`;
  const { id } = await mutate<{ id: string }>(api, "POST", "/api/v1/admin/locations", { code, name, timezone: "Asia/Jakarta", address: "Jalan Contoh 1", displayRecentLimit: 5, status: "ACTIVE" });
  const service = await mutate<Place["service"]>(api, "POST", "/api/v1/admin/services", {
    locationId: id,
    code: "UTAMA",
    prefix: "UJ",
    name: "Layanan Uji",
    expectedDurationMinutes: 5,
    dailyCapacity: 50,
    bookingHorizonDays: 7,
    registrationCutoffMinutes: 0,
    checkInOpensBeforeMinutes: 60,
    arrivalToleranceMinutes: 15,
    status: "ACTIVE",
  });
  await mutate(api, "PUT", `/api/v1/admin/services/${service.id}/schedule`, { days: [1, 2, 3, 4, 5, 6, 7].map((weekday) => ({ weekday, startTime: "00:00", endTime: "23:59" })) });
  const counters = await Promise.all([1, 2].map((number) => mutate<Place["counters"][number]>(api, "POST", "/api/v1/admin/counters", { locationId: id, number, name: `Meja ${number}`, serviceIds: [service.id], status: "ACTIVE" })));
  const [officer, colleague, supervisor] = await Promise.all(
    (["OFFICER", "OFFICER", "SUPERVISOR"] as const).map(async (role, index) => {
      const login = `uji.${mark}.${index}`;
      await mutate(api, "POST", "/api/v1/admin/users", { name: `${role === "OFFICER" ? "Petugas" : "Supervisor"} ${index} ${mark}`, login, password, role, locationIds: [id], status: "ACTIVE" });
      return login;
    }),
  );
  return { id, code, name, service, counters, officer: officer!, colleague: colleague!, supervisor: supervisor! };
}

type Open = (options?: BrowserContextOptions) => Promise<Page>;

export const test = base.extend<{ admin: APIRequestContext; place: Place; open: Open }>({
  /** API access as the seeded Administrator, for preparing data only. */
  admin: async ({ playwright, baseURL }, use) => {
    const api = await playwright.request.newContext({ baseURL, ignoreHTTPSErrors: true, storageState: adminState });
    await use(api);
    await api.dispose();
  },
  place: async ({ admin }, use) => use(await createPlace(admin)),
  /**
   * Opens another person's browser. Any uncaught error or blocked script in one
   * of them fails the test.
   */
  open: async ({ browser }, use) => {
    const problems: string[] = [];
    const contexts: Awaited<ReturnType<Browser["newContext"]>>[] = [];
    await use(async (options) => {
      const context = await browser.newContext(options);
      contexts.push(context);
      context.on("weberror", (problem) => problems.push(problem.error().message));
      context.on("console", (message) => {
        if (message.type() === "error" && !/Failed to load resource|ERR_INTERNET_DISCONNECTED/.test(message.text())) problems.push(message.text());
      });
      return context.newPage();
    });
    await Promise.all(contexts.map((context) => context.close()));
    expect(problems).toEqual([]);
  },
});

export async function login(page: Page, name: string, secret = password) {
  await page.goto("/staff/login");
  await page.getByLabel("Nama pengguna").fill(name);
  await page.getByLabel("Kata sandi").fill(secret);
  await page.getByRole("button", { name: "Masuk" }).click();
  await expect(page).not.toHaveURL(/staff\/login/);
}

/** Signs in through the form and opens a counter. */
export async function openCounter(page: Page, name: string, counter: number) {
  await login(page, name);
  await page.goto("/staff/counter");
  await page.getByRole("radio", { name: new RegExp(`Meja ${counter}`) }).check();
  await page.getByRole("button", { name: `Buka loket ${counter}` }).click();
  await expect(page.getByRole("heading", { level: 1, name: new RegExp(`Meja ${counter}`) })).toBeVisible();
}

/** Books for today through the pages a customer uses and returns the ticket number. */
export async function book(page: Page, place: Place, phone = newPhone()) {
  await page.goto(`/locations/${place.code}/services`);
  await page.getByRole("link", { name: `Pilih ${place.service.name}` }).click();
  await page.getByLabel("Nama lengkap").fill("Pelanggan Contoh");
  await page.getByLabel("Nomor telepon").fill(phone);
  await page.getByRole("checkbox").check();
  await page.getByRole("button", { name: "Ambil nomor antrean" }).click();
  await page.waitForURL(/\/q\/[^/]+$/);
  const number = page.getByRole("heading", { level: 1, name: /^UJ-\d{3}$/ });
  await expect(number).toBeVisible();
  return (await number.innerText()).trim();
}

/** Registers a customer at the location and checks them in. */
export async function walkIn(api: APIRequestContext, place: Place, today: string, consentVersion: string) {
  const issued = await mutate<{ publicId: string; ticket: { id: string; queueNumber: string; status: string } }>(api, "POST", "/api/v1/staff/queues", {
    serviceId: place.service.id,
    visitDate: today,
    fullName: "Pelanggan Datang",
    phone: newPhone(),
    consent: true,
    consentVersion,
    checkIn: true,
  });
  return { publicId: issued.publicId, ...issued.ticket };
}

export async function catalog(api: APIRequestContext, place: Place) {
  const { data } = (await (await api.get(`/api/v1/locations/${place.code}/services`)).json()) as { data: { consentVersion: string; services: { today: { date: string } }[] } };
  return { consentVersion: data.consentVersion, today: data.services[0]!.today.date };
}
