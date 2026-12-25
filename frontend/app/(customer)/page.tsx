import { DraftSlip } from "@/src/features/booking/draft-slip";
import { LocationPicker } from "@/src/features/booking/location-picker";
import { requestEarly } from "@/src/lib/api/early";

export default function CustomerHomePage() {
  requestEarly("/api/v1/locations");
  return (
    <div className="flex items-start justify-between gap-16">
      <div className="grid w-full max-w-xl gap-8">
        <div className="grid gap-3">
          <h1 className="text-4xl leading-[1.08] font-extrabold tracking-tight sm:text-5xl">Ambil antrean tanpa menunggu lama</h1>
          <p className="max-w-prose text-lg">Pilih lokasi, isi nama dan nomor telepon, lalu pantau giliran Anda dari ponsel. Tidak perlu membuat akun.</p>
        </div>
        <section aria-labelledby="pilih-lokasi" className="grid gap-4">
          <h2 className="text-xl font-bold" id="pilih-lokasi">
            Di mana Anda ingin dilayani?
          </h2>
          <LocationPicker />
        </section>
        <p className="max-w-prose text-ink-soft">Sudah punya tiket? Buka lagi tautan tiket yang Anda simpan. Jika tautannya hilang, tunjukkan identitas kepada petugas di lokasi.</p>
      </div>
      <DraftSlip />
    </div>
  );
}
