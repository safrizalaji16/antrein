import { catalog, expect, mutate, openCounter, signIn, test, walkIn, steady } from "./support";

declare global {
  interface Window {
    spoken: string[];
  }
}

test("layar publik tidak memuat data pelanggan dan hanya bersuara setelah diaktifkan", async ({ open, place, playwright, baseURL }) => {
  const desk = await playwright.request.newContext({ baseURL, ignoreHTTPSErrors: true });
  await signIn(desk, place.colleague);
  const { today, consentVersion } = await catalog(desk, place);
  const first = await walkIn(desk, place, today, consentVersion);
  const second = await walkIn(desk, place, today, consentVersion);

  const display = await open({ viewport: { width: 1920, height: 1080 } });
  // Records what would be spoken; a test machine has no loudspeaker.
  await display.addInitScript(() => {
    window.spoken = [];
    window.speechSynthesis.speak = (utterance) => {
      window.spoken.push(utterance.text);
      setTimeout(() => utterance.onend?.(new SpeechSynthesisEvent("end", { utterance })), 50);
    };
  });
  await display.goto(`/display/${place.code}`);
  const officer = await open();
  await openCounter(officer, place.officer, 1);
  await officer.getByRole("button", { name: "Panggil berikutnya" }).click();
  await expect(display.getByText(first.queueNumber).first()).toBeVisible({ timeout: 5_000 });
  expect(await display.evaluate(() => window.spoken)).toEqual([]);

  const body = await (await display.request.get(`/api/v1/displays/${place.code}`, steady)).text();
  for (const secret of ["Pelanggan", "0812", "+62", first.publicId, first.id]) expect(body).not.toContain(secret);

  await display.getByRole("button", { name: "Suara mati" }).click();
  await display.getByRole("checkbox", { name: /Bacakan nomor/ }).check();
  await display.keyboard.press("Escape");
  await officer.getByRole("button", { name: "Mulai layani" }).click();
  await officer.getByRole("button", { name: "Selesaikan layanan" }).click();
  await officer.getByRole("button", { name: "Panggil berikutnya" }).click();
  await expect(display.getByText(second.queueNumber).first()).toBeVisible({ timeout: 5_000 });
  await expect.poll(() => display.evaluate(() => window.spoken)).toEqual(["Nomor antrean U J 0 0 2, silakan menuju loket 1."]);
  await desk.dispose();
});

test("dua petugas memanggil bersamaan tanpa mendapat nomor yang sama", async ({ place, playwright, baseURL }) => {
  const people = await Promise.all(
    [place.officer, place.colleague].map(async (name, index) => {
      const api = await playwright.request.newContext({ baseURL, ignoreHTTPSErrors: true });
      await signIn(api, name);
      await mutate(api, "POST", "/api/v1/staff/counter-sessions", { counterId: place.counters[index]!.id, serviceId: null });
      return api;
    }),
  );
  const { today, consentVersion } = await catalog(people[0]!, place);
  for (let index = 0; index < 2; index += 1) await walkIn(people[0]!, place, today, consentVersion);
  const called = await Promise.all(people.map((api) => mutate<{ queueNumber: string }>(api, "POST", "/api/v1/staff/queues/next")));
  expect(called.map(({ queueNumber }) => queueNumber).sort()).toEqual(["UJ-001", "UJ-002"]);
  await Promise.all(people.map((api) => api.dispose()));
});
