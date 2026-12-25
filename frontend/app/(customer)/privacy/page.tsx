import type { Metadata } from "next";

import { LegalDocument, LegalSection, listClass } from "@/src/features/legal/document";

export const metadata: Metadata = { title: "Kebijakan privasi" };

export default function PrivacyPage() {
  return (
    <LegalDocument intro="Data apa yang kami minta, untuk apa, siapa yang melihatnya, dan kapan dihapus." title="Kebijakan privasi">
      <LegalSection title="Data yang dikumpulkan">
        <ul className={listClass}>
          <li>Nama lengkap dan nomor telepon yang Anda isi.</li>
          <li>Lokasi, layanan, tanggal kunjungan, dan jawaban pertanyaan tambahan bila layanan memintanya.</li>
          <li>Waktu dan status tiket, misalnya check-in, dipanggil, dan selesai.</li>
          <li>Versi pemberitahuan privasi yang Anda setujui dan waktunya.</li>
        </ul>
        <p>Kami tidak meminta data kesehatan, keuangan, biometrik, atau data anak. Pendaftaran mandiri hanya untuk orang berusia 18 tahun atau lebih.</p>
      </LegalSection>
      <LegalSection title="Kegunaannya">
        <ul className={listClass}>
          <li>Menerbitkan tiket dan memanggil giliran Anda.</li>
          <li>Mencocokkan tiket saat Anda datang atau kehilangan tautan.</li>
          <li>Mencegah satu nomor telepon memegang beberapa tiket aktif untuk layanan dan tanggal yang sama.</li>
          <li>Menyusun laporan jumlah dan waktu antrean tanpa nama dan nomor telepon.</li>
        </ul>
        <p>Data tidak dipakai untuk iklan atau pemasaran, tidak dijual, dan tidak dibagikan ke penyedia pesan pihak ketiga.</p>
      </LegalSection>
      <LegalSection title="Siapa yang dapat melihatnya">
        <p>Petugas di lokasi melihat nama singkat dan empat angka terakhir nomor telepon. Layar umum hanya menampilkan nomor antrean dan loket. Nama dan nomor telepon disimpan dalam bentuk terenkripsi.</p>
      </LegalSection>
      <LegalSection title="Berapa lama disimpan">
        <ul className={listClass}>
          <li>Nama, nomor telepon, dan rincian tiket dihapus paling lambat 90 hari setelah tiket selesai, dibatalkan, atau tidak berlaku.</li>
          <li>Tautan tiket berhenti berlaku paling lambat 7 hari setelah tiket selesai.</li>
          <li>Catatan audit tindakan petugas disimpan 24 bulan tanpa nama dan nomor telepon Anda.</li>
        </ul>
        <p>Penghapusan dapat ditunda bila hukum mewajibkan penyimpanan lebih lama.</p>
      </LegalSection>
      <LegalSection title="Pemberitahuan dan penyimpanan di perangkat">
        <p>Pemberitahuan browser hanya aktif bila Anda menyalakannya di halaman tiket, dan dapat dimatikan kapan saja. Isinya tidak memuat nama, nomor telepon, atau nomor antrean. Halaman pelanggan tidak memakai cookie pelacak.</p>
      </LegalSection>
      <LegalSection title="Hak Anda">
        <p>Anda dapat meminta salinan, perbaikan, atau penghapusan data, serta menanyakan cara data diproses, sesuai Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi. Sampaikan kepada petugas di lokasi dengan menunjukkan kode tiket Anda. Identitas Anda akan diperiksa lebih dulu.</p>
      </LegalSection>
      <LegalSection title="Pengendali data">
        <p>Pengendali data adalah organisasi yang mengoperasikan lokasi layanan tempat Anda mendaftar. Kontaknya tercantum di halaman tiket. Pemasangan ini masih untuk pengembangan dan uji coba lokal, jadi jangan memasukkan data pribadi yang sebenarnya.</p>
      </LegalSection>
      <p className="text-ink-soft">Versi PRIVACY_POLICY_V1, berlaku sejak 2 Agustus 2026.</p>
    </LegalDocument>
  );
}
