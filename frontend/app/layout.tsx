import type { Metadata, Viewport } from "next";
import { connection } from "next/server";
import type { ReactNode } from "react";

import "./globals.css";
import { number, text } from "./fonts";

export const metadata: Metadata = {
  title: { default: "Antrein", template: "%s | Antrein" },
  description: "Ambil nomor antrean dari ponsel dan datang saat giliran sudah dekat.",
};

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: "#e9edf5",
};

export default async function RootLayout({ children }: Readonly<{ children: ReactNode }>) {
  // The CSP nonce differs per request, so no page may be prerendered.
  await connection();
  return (
    <html className={`${text.variable} ${number.variable}`} lang="id">
      <body className="font-sans">{children}</body>
    </html>
  );
}
