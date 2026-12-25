import localFont from "next/font/local";

/** Text face designed for readers with low vision; the name avoids lookalike glyphs. */
export const text = localFont({
  src: "./fonts/atkinson-hyperlegible-next-latin-wght-normal.woff2",
  weight: "200 800",
  variable: "--face-text",
  display: "swap",
  fallback: ["ui-sans-serif", "system-ui", "sans-serif"],
});

/** Signage face for queue and counter numbers. */
export const number = localFont({
  src: [
    { path: "./fonts/barlow-condensed-latin-600-normal.woff2", weight: "600" },
    { path: "./fonts/barlow-condensed-latin-700-normal.woff2", weight: "700" },
  ],
  variable: "--face-number",
  display: "swap",
  fallback: ["Arial Narrow", "ui-sans-serif", "sans-serif"],
});
