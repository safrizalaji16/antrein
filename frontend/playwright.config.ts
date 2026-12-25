import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "@playwright/test";

const directory = path.dirname(fileURLToPath(import.meta.url));

/** `make up && make seed` puts the password of the seeded accounts in deploy/.env. */
function seedPassword() {
  try {
    return /^SEED_PASSWORD=(.+)$/m.exec(readFileSync(path.join(directory, "../deploy/.env"), "utf8"))?.[1];
  } catch {
    return undefined;
  }
}
process.env.E2E_ADMIN_PASSWORD ??= seedPassword();

export default defineConfig({
  testDir: "../tests/e2e",
  outputDir: "test-results/output",
  globalSetup: "../tests/e2e/setup.ts",
  tsconfig: "../tests/e2e/tsconfig.json",
  fullyParallel: true,
  workers: 4,
  timeout: 60_000,
  expect: { timeout: 10_000 },
  forbidOnly: Boolean(process.env.CI),
  reporter: "list",
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "https://antrein.localhost",
    // The local certificate authority is not in the browser's trust store.
    ignoreHTTPSErrors: true,
    channel: "chrome",
    // Service workers need the flag as well; the option above does not reach them.
    launchOptions: { args: ["--ignore-certificate-errors"] },
    locale: "id-ID",
    timezoneId: "Asia/Jakarta",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  projects: [
    { name: "journeys", testIgnore: "speed.spec.ts" },
    // Page timings mean nothing while other browsers use the same processor.
    { name: "speed", testMatch: "speed.spec.ts", dependencies: ["journeys"] },
  ],
});
