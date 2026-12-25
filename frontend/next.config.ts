import path from "node:path";
import { fileURLToPath } from "node:url";
import type { NextConfig } from "next";

const root = path.dirname(fileURLToPath(import.meta.url));

/** `no-referrer` keeps ticket links, which are capabilities, out of every Referer. */
const securityHeaders = [
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "X-Frame-Options", value: "DENY" },
  { key: "Referrer-Policy", value: "no-referrer" },
  { key: "Permissions-Policy", value: "camera=(self), microphone=(), geolocation=(), payment=(), usb=()" },
  { key: "Cross-Origin-Opener-Policy", value: "same-origin" },
];

/** Pages that show a ticket or internal data must not survive in a browser or proxy cache. */
const privatePages = ["/q/:path*", "/staff/:path*", "/admin/:path*"];

const nextConfig: NextConfig = {
  poweredByHeader: false,
  // The AGENTS.md of the repository is the only one; "next dev" must not add another.
  agentRules: false,
  experimental: { agentUpgrade: false },
  output: "standalone",
  // The app has no raster images. This also closes the /_next/image endpoint.
  images: { unoptimized: true },
  // Lockfiles outside the repository must not move the root of the build.
  outputFileTracingRoot: root,
  turbopack: { root },
  // The browser reaches Next.js through the HTTPS reverse proxy in development.
  allowedDevOrigins: ["antrein.localhost"],
  headers: () =>
    Promise.resolve([
      { source: "/:path*", headers: securityHeaders },
      ...privatePages.map((source) => ({ source, headers: [{ key: "Cache-Control", value: "private, no-store" }] })),
    ]),
};

export default nextConfig;
