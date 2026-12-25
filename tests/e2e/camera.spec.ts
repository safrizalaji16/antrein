import { writeFileSync } from "node:fs";
import { chromium } from "@playwright/test";

import { book, expect, login, mobile, origin, test } from "./support";

/** A still grey image as an uncompressed Y4M clip, which Chrome can play as a camera. */
function y4m(luma: Uint8Array, size: number) {
  const chroma = Buffer.alloc(size * size * 0.5, 128);
  return Buffer.concat([Buffer.from(`YUV4MPEG2 W${size} H${size} F10:1 Ip A1:1 C420\n`), ...Array.from({ length: 2 }, () => Buffer.concat([Buffer.from("FRAME\n"), luma, chroma]))]);
}

test("kamera di halaman tiket membaca QR lokasi yang sedang tampil", async ({ open, place }, info) => {
  const officer = await open();
  await login(officer, place.officer);
  await officer.goto("/staff/check-in-qr");
  const qr = officer.getByRole("img", { name: `Kode QR check-in ${place.name}` });
  await expect(qr).toBeVisible();
  const screenshot = (await qr.screenshot()).toString("base64");
  const size = 480;
  const luma = await officer.evaluate(
    async ({ screenshot, size }) => {
      const image = new Image();
      image.src = `data:image/png;base64,${screenshot}`;
      await image.decode();
      const canvas = document.createElement("canvas");
      canvas.width = canvas.height = size;
      const context = canvas.getContext("2d")!;
      context.fillStyle = "white";
      context.fillRect(0, 0, size, size);
      context.drawImage(image, 50, 50, size - 100, size - 100);
      const { data } = context.getImageData(0, 0, size, size);
      return Array.from({ length: size * size }, (_, index) => data[index * 4]!);
    },
    { screenshot, size },
  );
  const clip = info.outputPath("kamera.y4m");
  writeFileSync(clip, y4m(Uint8Array.from(luma), size));

  const browser = await chromium.launch({ channel: "chrome", args: ["--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream", `--use-file-for-fake-video-capture=${clip}`] });
  try {
    const context = await browser.newContext({ baseURL: origin, ignoreHTTPSErrors: true, viewport: mobile, permissions: ["camera"], locale: "id-ID" });
    const customer = await context.newPage();
    await book(customer, place);
    await customer.getByRole("link", { name: "Check-in di lokasi" }).click();
    await customer.getByRole("button", { name: "Buka kamera" }).click();
    await expect(customer.getByText("Anda berikutnya").first()).toBeVisible({ timeout: 20_000 });
  } finally {
    await browser.close();
  }
});
