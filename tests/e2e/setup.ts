import { mkdirSync } from "node:fs";
import path from "node:path";
import { request, type FullConfig } from "@playwright/test";

import { adminState, signIn } from "./support";

/** Signs the seeded Administrator in once; every test shares that session. */
export default async function setup(config: FullConfig) {
  const baseURL = config.projects[0]?.use.baseURL;
  const password = process.env.E2E_ADMIN_PASSWORD;
  if (!password) throw new Error("E2E_ADMIN_PASSWORD is not set and deploy/.env has no SEED_PASSWORD");
  const api = await request.newContext({ baseURL, ignoreHTTPSErrors: true });
  await signIn(api, "admin", password);
  mkdirSync(path.dirname(adminState), { recursive: true });
  await api.storageState({ path: adminState });
  await api.dispose();
}
