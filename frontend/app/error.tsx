"use client";

import { Button } from "@/src/components/button";

/** Last resort for a rendering fault. The digest matches the server log entry. */
export default function ErrorPage({ error, reset }: Readonly<{ error: Error & { digest?: string }; reset: () => void }>) {
  return (
    <main className="mx-auto grid max-w-xl gap-4 px-4 py-12" id="konten">
      <h1 className="text-3xl font-extrabold tracking-tight">Halaman ini gagal ditampilkan</h1>
      <p className="text-lg">Data antrean Anda tetap aman di server. Muat ulang halaman untuk melanjutkan.</p>
      {error.digest && <p className="text-base">Kode bantuan: {error.digest}</p>}
      <Button className="justify-self-start" icon="refresh" onClick={reset}>
        Muat ulang
      </Button>
    </main>
  );
}
