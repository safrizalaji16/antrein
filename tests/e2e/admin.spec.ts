import { readFileSync } from "node:fs";

import { adminState, book, expect, mobile, test } from "./support";

const today = () => new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Jakarta" }).format(new Date());

test("administrator menyiapkan layanan baru sampai dapat dipesan, lalu menutup hari ini", async ({ open, place }) => {
  const [admin, customer] = await Promise.all([open({ storageState: adminState }), open({ viewport: mobile })]);
  await admin.goto("/admin/services");
  await admin.getByLabel("Lokasi", { exact: true }).selectOption({ label: place.name });
  await admin.getByRole("button", { name: "Tambah layanan" }).click();
  const form = admin.getByRole("dialog");
  await form.getByRole("button", { name: "Tambah layanan" }).click();
  await expect(form.locator("[aria-invalid=true]").first()).toBeFocused();
  await form.getByLabel("Nama layanan").fill("Layanan Kedua");
  await form.getByLabel("Kode", { exact: false }).first().fill("KEDUA");
  await form.getByLabel("Awalan nomor").fill("KD");
  await form.getByRole("button", { name: "Tambah layanan" }).click();
  await expect(form).toBeHidden();
  await expect(admin.getByRole("table")).toContainText("Layanan Kedua");

  await admin.goto("/admin/schedules");
  await admin.getByLabel("Layanan", { exact: true }).selectOption({ label: "Layanan Kedua" });
  for (const day of ["Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"]) await admin.getByRole("checkbox", { name: day }).check();
  for (const field of await admin.getByLabel("Mulai").all()) await field.fill("00:00");
  for (const field of await admin.getByLabel("Selesai").all()) await field.fill("23:59");
  await admin.getByRole("button", { name: "Simpan jam mingguan" }).click();
  await expect(admin.getByText("Jam mingguan disimpan.")).toBeVisible();

  await customer.goto(`/locations/${place.code}/services`);
  await expect(customer.getByRole("link", { name: "Pilih Layanan Kedua" })).toBeVisible();
  await book(customer, place);

  await admin.getByRole("button", { name: "Tambah pengecualian" }).click();
  const exception = admin.getByRole("dialog");
  await exception.getByLabel("Tanggal").fill(today());
  await exception.getByLabel(/Keterangan untuk pelanggan/).fill("Libur uji");
  await exception.getByLabel("Alasan").selectOption({ index: 1 });
  await exception.getByRole("button", { name: "Tambah pengecualian" }).click();
  await expect(admin.getByText(/Ada 1 tiket aktif di tanggal itu/)).toBeVisible();
  // The combined schedule follows at once: closed today, weekly hours on the other days.
  const combined = admin.getByRole("table", { name: "Jadwal gabungan per tanggal" });
  await expect(combined.getByText("Tutup. Libur uji")).toHaveCount(2);
  await expect(combined.getByText(/^00.00 sampai 23.59, kuota/).first()).toBeVisible();

  await customer.goto(`/locations/${place.code}/services`);
  await expect(customer.getByText("Libur uji").first()).toBeVisible();
});

test("laporan dapat diunduh sebagai CSV dan unduhannya tercatat di audit", async ({ open, place }) => {
  const [admin, customer] = await Promise.all([open({ storageState: adminState }), open({ viewport: mobile })]);
  await book(customer, place);
  await admin.goto("/admin/reports");
  await admin.getByLabel("Lokasi", { exact: true }).first().selectOption({ label: place.name });
  await expect(admin.getByRole("heading", { name: "Tiket terbit per hari" }).or(admin.getByText("Tiket terbit per hari"))).toBeVisible();
  const [download] = await Promise.all([admin.waitForEvent("download"), admin.getByRole("button", { name: "Unduh CSV" }).click()]);
  const csv = readFileSync(await download.path(), "utf8");
  expect(csv).toContain("Layanan Uji");
  expect(csv).not.toContain("Pelanggan Contoh");

  await admin.goto("/admin/audit");
  await expect(admin.getByRole("listitem").filter({ hasText: "Laporan diunduh" }).first()).toBeVisible();
});

test("administrator menambah pengguna yang langsung dapat masuk", async ({ open, place }) => {
  const admin = await open({ storageState: adminState });
  await admin.goto("/admin/users");
  await admin.getByRole("button", { name: "Tambah pengguna" }).click();
  const form = admin.getByRole("dialog");
  const login = `baru.${place.code.toLowerCase()}`;
  await form.getByLabel("Nama", { exact: true }).fill(`Petugas Baru ${place.code}`);
  await form.getByLabel("Nama pengguna").fill(login);
  await form.getByLabel("Kata sandi awal").fill("pendek");
  await form.getByRole("checkbox", { name: place.name }).check();
  await form.getByRole("button", { name: "Tambah pengguna" }).click();
  await expect(form.getByLabel("Kata sandi awal")).toBeFocused();
  await form.getByLabel("Kata sandi awal").fill("sandi-baru-sintetis");
  await form.getByRole("button", { name: "Tambah pengguna" }).click();
  await expect(admin.getByText("Data pengguna disimpan.")).toBeVisible();

  const officer = await open();
  await officer.goto("/staff/login");
  await officer.getByLabel("Nama pengguna").fill(login);
  await officer.getByLabel("Kata sandi").fill("sandi-baru-sintetis");
  await officer.getByRole("button", { name: "Masuk" }).click();
  await expect(officer.getByText(`Petugas Baru ${place.code}`).first()).toBeVisible();
});
