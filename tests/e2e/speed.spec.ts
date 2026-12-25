import type { Page } from "@playwright/test";

import { book, expect, mobile, test } from "./support";

/** The "slow 4G" profile of Lighthouse on a phone with a quarter of this processor's speed. */
async function slowPhone(page: Page) {
  const session = await page.context().newCDPSession(page);
  await session.send("Network.enable");
  await session.send("Network.setCacheDisabled", { cacheDisabled: true });
  await session.send("Network.emulateNetworkConditions", { offline: false, latency: 150, downloadThroughput: (1.6 * 1024 * 1024) / 8, uploadThroughput: (750 * 1024) / 8 });
  await session.send("Emulation.setCPUThrottlingRate", { rate: 4 });
}

/** Time until the largest element is visible, in milliseconds. */
async function largestPaint(page: Page, path: string) {
  await page.goto(path, { waitUntil: "load" });
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await expect(page.getByRole("status").filter({ hasText: /^Memuat/ })).toHaveCount(0);
  return page.evaluate(
    () =>
      new Promise<number>((resolve) => {
        new PerformanceObserver((list) => resolve(Math.round(list.getEntries().at(-1)!.startTime))).observe({ type: "largest-contentful-paint", buffered: true });
      }),
  );
}

test("halaman pelanggan terbuka dalam tiga detik di ponsel lambat", async ({ open, place }, info) => {
  const page = await open({ viewport: mobile });
  await book(page, place);
  const ticket = new URL(page.url()).pathname;
  await slowPhone(page);
  for (const [name, path] of Object.entries({ beranda: "/", layanan: `/locations/${place.code}/services`, formulir: `/book?location=${place.code}&service=${place.service.id}`, tiket: ticket, layar: `/display/${place.code}` })) {
    const time = await largestPaint(page, path);
    info.annotations.push({ type: "LCP", description: `${name}: ${time} ms` });
    expect(time, name).toBeLessThan(3_000);
  }
});
