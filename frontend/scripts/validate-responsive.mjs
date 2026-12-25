// Smallest-viewport check of the public entry pages. It needs the running, seeded stack.
import { chromium } from "@playwright/test";
import process from "node:process";

const baseURL = process.env.ANTREIN_FRONTEND_URL ?? "https://antrein.localhost";
const width = 320;
const routes = [
  ["/", "Ambil antrean tanpa menunggu lama"],
  ["/staff/login", "Portal petugas"],
  ["/privacy", /privasi/i],
  ["/display/JKT", /./],
];

const browser = await chromium.launch({
  executablePath: process.env.CHROME_PATH ?? "/usr/bin/google-chrome",
  headless: true,
});

try {
  // Caddy signs the local certificate with its own authority.
  const context = await browser.newContext({ viewport: { width, height: 800 }, ignoreHTTPSErrors: true });
  const page = await context.newPage();
  const problems = [];
  page.on("pageerror", (error) => problems.push(`page: ${error.message}`));
  page.on("response", (response) => {
    // A visitor without a session is the normal case on these pages.
    const anonymous = response.status() === 401 && response.url().endsWith("/api/v1/auth/session");
    if (response.status() >= 400 && !anonymous) problems.push(`response: ${response.status()} ${response.url()}`);
  });

  for (const [path, heading] of routes) {
    // Live pages keep a stream open, so the network never becomes idle.
    const response = await page.goto(`${baseURL}${path}`, { waitUntil: "load" });
    if (!response?.ok()) throw new Error(`${path} returned HTTP ${response?.status()}`);
    await page.getByRole("heading", { level: 1, name: heading }).waitFor();
    const { scrollWidth, language } = await page.evaluate(() => ({
      scrollWidth: globalThis.document.documentElement.scrollWidth,
      language: globalThis.document.documentElement.lang,
    }));
    if (scrollWidth > width) throw new Error(`${path} overflows horizontally: ${scrollWidth} > ${width}`);
    if (language !== "id") throw new Error(`${path} document language is ${language}`);
  }

  await page.goto(baseURL, { waitUntil: "load" });
  await page.getByRole("heading", { level: 1 }).waitFor();
  await page.keyboard.press("Tab");
  const focused = await page.evaluate(() => globalThis.document.activeElement?.textContent?.trim());
  if (focused !== "Lewati ke isi halaman") throw new Error(`first keyboard focus is ${focused ?? "missing"}`);
  if (problems.length) throw new Error(problems.join("\n"));
  globalThis.console.log(`Responsive browser validation passed at ${width} CSS pixels`);
} finally {
  await browser.close();
}
