import { AppShell } from "@/src/components/app-shell";
import { ButtonLink } from "@/src/components/button";

export default function NotFound() {
  return (
    <AppShell>
      <div className="grid max-w-xl gap-4">
        <h1 className="text-3xl font-extrabold tracking-tight sm:text-4xl">Halaman tidak ditemukan</h1>
        <p className="text-lg">Alamat ini tidak ada atau sudah berubah. Periksa lagi tautannya, atau mulai dari pemilihan lokasi.</p>
        <ButtonLink className="justify-self-start" href="/">
          Pilih lokasi
        </ButtonLink>
      </div>
    </AppShell>
  );
}
