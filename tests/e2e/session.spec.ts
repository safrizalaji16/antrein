import { expect, login, password, test, steady } from "./support";

test("masuk kembali ke halaman yang dituju dan menolak sandi salah", async ({ open, place }) => {
  const page = await open();
  await page.goto("/staff/queues");
  await page.waitForURL(/\/staff\/login\?next=%2Fstaff%2Fqueues/);
  await page.getByLabel("Nama pengguna").fill(place.officer);
  await page.getByLabel("Kata sandi").fill("bukan-sandinya");
  await page.getByRole("button", { name: "Masuk" }).click();
  await expect(page.getByRole("alert").filter({ hasText: "kata sandi" })).toBeVisible();
  await page.getByLabel("Kata sandi").fill(password);
  await page.getByRole("button", { name: "Masuk" }).click();
  await expect(page).toHaveURL(/\/staff\/queues$/);
});

test("petugas tidak dapat membuka halaman administrator", async ({ open, place }) => {
  const page = await open();
  await login(page, place.officer);
  await expect(page.getByRole("link", { name: "Pengguna" })).toHaveCount(0);
  await page.goto("/admin/users");
  await expect(page.getByRole("heading", { name: "Halaman ini di luar izin Anda" })).toBeVisible();
  expect((await page.request.get("/api/v1/admin/users", steady)).status()).toBe(403);
});

test("sesi yang kedaluwarsa diperbarui sekali untuk semua tab, dan keluar berlaku di semua tab", async ({ open, place }) => {
  const first = await open();
  await login(first, place.officer);
  const context = first.context();
  const second = await context.newPage();
  await second.goto("/staff/queues");
  await expect(second.getByRole("heading", { name: "Daftar antrean" })).toBeVisible();

  let refreshes = 0;
  context.on("request", (request) => {
    if (request.url().endsWith("/auth/refresh")) refreshes += 1;
  });
  const cookies = await context.cookies();
  const access = cookies.find((cookie) => /access/.test(cookie.name));
  expect(access).toMatchObject({ httpOnly: true, secure: true });
  await context.clearCookies({ name: access!.name });
  await Promise.all([first.goto("/staff/walk-in"), second.goto("/staff/check-in-qr")]);
  await expect(first.getByRole("heading", { name: "Daftarkan di tempat" })).toBeVisible();
  await expect(second.getByText("Pindai untuk check-in")).toBeVisible();
  expect(refreshes).toBe(1);

  await first.getByRole("button", { name: "Keluar" }).click();
  await expect(first).toHaveURL(/staff\/login/);
  await expect(second).toHaveURL(/staff\/login/);
  expect((await context.request.get("/api/v1/auth/session", steady)).status()).toBe(401);
});
