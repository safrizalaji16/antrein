import type { Page } from "@playwright/test";

import { adminState, book, expect, mobile, test, steady } from "./support";

/** Visible text whose contrast is under WCAG 2.1 AA: 4.5, or 3 for large text. */
function lowContrast() {
  const pen = document.createElement("canvas").getContext("2d", { willReadFrequently: true })!;
  type Color = [number, number, number, number];
  const read = (value: string): Color => {
    pen.clearRect(0, 0, 1, 1);
    pen.fillStyle = value;
    pen.fillRect(0, 0, 1, 1);
    const [red = 0, green = 0, blue = 0, alpha = 0] = pen.getImageData(0, 0, 1, 1).data;
    return [red, green, blue, alpha / 255];
  };
  const over = (top: Color, below: Color): Color => [0, 1, 2].map((index) => top[index]! * top[3] + below[index]! * (1 - top[3])).concat(1) as Color;
  const luminance = (color: Color) => {
    const [red, green, blue] = color.slice(0, 3).map((part) => (part / 255 <= 0.04045 ? part / 255 / 12.92 : ((part / 255 + 0.055) / 1.055) ** 2.4)) as [number, number, number];
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
  };
  const background = (element: Element | null): Color => {
    if (!element) return [255, 255, 255, 1];
    const own = read(getComputedStyle(element).backgroundColor);
    return own[3] === 1 ? own : over(own, background(element.parentElement));
  };
  return [...document.body.querySelectorAll<HTMLElement>("*")]
    .filter((element) => [...element.childNodes].some((node) => node.nodeType === Node.TEXT_NODE && node.textContent?.trim()))
    .filter((element) => element.checkVisibility({ opacityProperty: true, visibilityProperty: true }) && !element.closest(":disabled, [aria-disabled=true], script, style, .sr-only"))
    .flatMap((element) => {
      const style = getComputedStyle(element);
      const behind = background(element);
      const [light, dark] = [luminance(over(read(style.color), behind)), luminance(behind)].sort((a, b) => b - a) as [number, number];
      const size = parseFloat(style.fontSize);
      const large = size >= 24 || (size >= 18.66 && Number(style.fontWeight) >= 700);
      const ratio = (light + 0.05) / (dark + 0.05);
      return ratio < (large ? 3 : 4.5) ? [`${ratio.toFixed(2)} ${element.textContent?.trim().slice(0, 40)}`] : [];
    });
}

/** Reflow, language, one main heading, labelled controls, contrast and a skip link on every page. */
async function inspect(page: Page, path: string) {
  await page.goto(path);
  await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
  await expect(page.getByRole("status").filter({ hasText: /^Memuat|^Menyusun|^Memeriksa/ })).toHaveCount(0);
  const facts = await page.evaluate(() => ({
    language: document.documentElement.lang,
    overflow: document.documentElement.scrollWidth - window.innerWidth,
    nameless: [...document.querySelectorAll<HTMLElement>("button, a[href], input:not([type=hidden]), select, textarea")]
      .filter((element) => {
        const labels = "labels" in element ? [...((element as HTMLInputElement).labels ?? [])].map((label) => label.textContent) : [];
        return ![element.getAttribute("aria-label"), element.textContent, ...labels].some((text) => text?.trim());
      })
      .map((element) => element.outerHTML.slice(0, 120)),
    ids: [...document.querySelectorAll("[id]")].map((element) => element.id).filter((id, index, all) => all.indexOf(id) !== index),
  }));
  expect(facts, path).toEqual({ language: "id", overflow: 0, nameless: [], ids: [] });
  expect(await page.evaluate(lowContrast), `kontras ${path}`).toEqual([]);
}

test("halaman pelanggan utuh di layar 320 piksel", async ({ open, place }) => {
  const page = await open({ viewport: mobile });
  await book(page, place);
  const ticket = new URL(page.url()).pathname;
  for (const path of ["/", `/locations/${place.code}/services`, `/book?location=${place.code}&service=${place.service.id}`, ticket, `${ticket}/check-in`, "/check-in", "/privacy", "/terms", "/staff/login", `/display/${place.code}`, "/q/tidak-ada"]) await inspect(page, path);
  await page.goto("/");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("link", { name: "Lewati ke isi halaman" })).toBeFocused();
});

test("halaman petugas dan administrator utuh di layar 320 piksel", async ({ open }) => {
  const page = await open({ viewport: mobile, storageState: adminState });
  for (const path of ["/staff/counter", "/staff/queues", "/staff/walk-in", "/staff/check-in-qr", "/admin/operations", "/admin/reports", "/admin/locations", "/admin/services", "/admin/schedules", "/admin/counters", "/admin/users", "/admin/audit"]) await inspect(page, path);
});

test("dokumen memakai kebijakan keamanan dan tiket tidak disimpan cache", async ({ open, place }) => {
  const page = await open();
  await book(page, place);
  const headers = (await page.reload())!.headers();
  expect(headers["content-security-policy"]).toMatch(/script-src 'self' 'nonce-[^']+' 'strict-dynamic'/);
  expect(headers).toMatchObject({ "referrer-policy": "no-referrer", "x-content-type-options": "nosniff", "x-frame-options": "DENY" });
  expect(headers["cache-control"]).toContain("no-store");
  const api = await page.request.get(`/api/v1${new URL(page.url()).pathname.replace("/q/", "/queues/")}`, steady);
  expect(api.headers()["cache-control"]).toContain("no-store");
});
