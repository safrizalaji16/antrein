import { book, expect, login, mobile, newPhone, openCounter, test, steady } from "./support";

test("daring, check-in QR, dipanggil, dilayani, selesai", async ({ open, place }) => {
  const [customer, officer, display] = await Promise.all([open({ viewport: mobile }), open(), open({ viewport: { width: 1920, height: 1080 } })]);
  const number = await book(customer, place);
  await expect(customer.getByText("Saatnya check-in di lokasi").first()).toBeVisible();

  await openCounter(officer, place.officer, 1);
  await expect(officer.getByText("1 orang sudah mendaftar tetapi belum check-in.")).toBeVisible();
  await display.goto(`/display/${place.code}`);
  await expect(display.getByRole("heading", { name: place.name })).toBeVisible();
  await expect(display.getByText("Belum ada nomor yang dipanggil")).toBeVisible();

  // The location QR opens the landing page; the ticket picks the scan up.
  const { data } = (await (await officer.request.get(`/api/v1/staff/locations/${place.id}/check-in-challenge`, steady)).json()) as { data: { challenge: string } };
  const ticketUrl = customer.url();
  await customer.goto(`/check-in#${data.challenge}`);
  await expect(customer.getByText("QR lokasi sudah terbaca.")).toBeVisible();
  expect(customer.url()).not.toContain(data.challenge);
  await customer.goto(ticketUrl);
  await customer.getByRole("button", { name: "Check-in sekarang" }).click();
  await expect(customer.getByText("Anda berikutnya").first()).toBeVisible();

  // Nothing is reloaded from here on: every change arrives by itself, within five seconds.
  const soon = { timeout: 5_000 };
  await expect(officer.getByRole("heading", { name: "1 pelanggan siap dipanggil" })).toBeVisible(soon);
  await officer.getByRole("button", { name: "Panggil berikutnya" }).click();
  await expect(customer.getByText("Menuju loket 1").first()).toBeVisible(soon);
  await expect(display.getByText(number).first()).toBeVisible(soon);
  await expect(display.getByText("Belum ada nomor yang dipanggil")).toBeHidden();

  await officer.getByRole("button", { name: "Mulai layani" }).click();
  await expect(customer.getByText("Anda sedang dilayani").first()).toBeVisible(soon);
  await officer.getByLabel(/Catatan internal/).fill("Berkas lengkap");
  await officer.getByRole("button", { name: "Selesaikan layanan" }).click();
  await expect(customer.getByText("Layanan selesai").first()).toBeVisible(soon);
  await expect(display.getByText("Menunggu panggilan berikutnya")).toBeVisible(soon);
  await expect(officer.getByRole("heading", { name: "Belum ada yang siap dipanggil" })).toBeVisible();
});

test("pelanggan membatalkan tiket dan ditolak saat mendaftar ganda", async ({ open, place }) => {
  const page = await open({ viewport: mobile });
  const phone = newPhone();
  const number = await book(page, place, phone);

  const second = await open({ viewport: mobile });
  await second.goto(`/locations/${place.code}/services`);
  await second.getByRole("link", { name: "Pilih Layanan Uji" }).click();
  await second.getByLabel("Nama lengkap").fill("Pelanggan Contoh");
  await second.getByLabel("Nomor telepon").fill(`+62 ${phone.slice(1, 4)}-${phone.slice(4, 8)}-${phone.slice(8)}`);
  await second.getByRole("checkbox").check();
  await second.getByRole("button", { name: "Ambil nomor antrean" }).click();
  await expect(second.getByRole("alert").filter({ hasText: /tiket aktif/i })).toBeVisible();

  await page.getByRole("button", { name: "Batalkan tiket" }).click();
  await page.getByRole("dialog", { name: `Batalkan tiket ${number}?` }).getByRole("button", { name: "Batalkan tiket" }).click();
  await expect(page.getByText("Tiket dibatalkan").first()).toBeVisible();
  await expect(page.getByRole("button", { name: "Batalkan tiket" })).toBeHidden();

  await second.getByRole("button", { name: "Ambil nomor antrean" }).click();
  await second.waitForURL(/\/q\//);
  await expect(second.getByRole("heading", { level: 1 })).toHaveText("UJ-002");
});

test("tiket tetap terbaca saat koneksi putus dan pulih sendiri", async ({ open, place }) => {
  const page = await open({ viewport: mobile });
  const number = await book(page, place);
  await page.context().setOffline(true);
  await expect(page.getByText("Perangkat sedang offline.")).toBeVisible();
  await expect(page.getByRole("heading", { level: 1, name: number })).toBeVisible();
  await page.context().setOffline(false);
  await expect(page.getByText("Perangkat sedang offline.")).toBeHidden();
});

test("daftar di tempat memakai urutan nomor yang sama", async ({ open, place }) => {
  const customer = await open({ viewport: mobile });
  expect(await book(customer, place)).toBe("UJ-001");

  const officer = await open();
  await login(officer, place.officer);
  await officer.goto("/staff/walk-in");
  await officer.getByLabel("Layanan", { exact: true }).selectOption({ index: 1 });
  await officer.getByLabel("Nama lengkap pelanggan").fill("Pelanggan Datang");
  const phone = newPhone();
  await officer.getByLabel("Nomor telepon pelanggan").fill(phone.replace(/(.{4})(.{4})/, "$1 $2 "));
  await officer.getByRole("checkbox").last().check();
  await officer.getByRole("button", { name: "Terbitkan nomor" }).click();
  await expect(officer.getByText("Nomor sudah terbit")).toBeVisible();
  await expect(officer.getByText("UJ-002").first()).toBeVisible();

  // Staff lists show a masked customer, never the full identity.
  await officer.getByRole("link", { name: "Daftar antrean" }).click();
  await expect(officer.getByRole("table")).toContainText("UJ-002");
  await expect(officer.locator("body")).not.toContainText(phone);
  await expect(officer.locator("body")).not.toContainText("Pelanggan Datang");
});
