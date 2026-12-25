import type { Metadata } from "next";

import { LegalDocument, LegalSection, listClass } from "@/src/features/legal/document";

export const metadata: Metadata = { title: "Ketentuan layanan" };

export default function TermsPage() {
  return (
    <LegalDocument intro="Aturan singkat supaya antrean berjalan adil untuk semua orang." title="Ketentuan layanan">
      <LegalSection title="Mengambil nomor">
        <ul className={listClass}>
          <li>Isi nama dan nomor telepon yang benar. Petugas dapat membatalkan tiket ganda atau tiket yang disalahgunakan.</li>
          <li>Satu nomor telepon hanya dapat memegang satu tiket aktif untuk layanan dan tanggal yang sama.</li>
          <li>Pendaftaran daring dan di tempat memakai urutan dan kuota yang sama.</li>
        </ul>
      </LegalSection>
      <LegalSection title="Waktu adalah perkiraan">
        <p>Perkiraan giliran dihitung dari antrean yang sedang berjalan dan dapat maju atau mundur. Tiket bukan janji temu pada jam tertentu.</p>
      </LegalSection>
      <LegalSection title="Check-in">
        <p>Check-in hanya dapat dilakukan di lokasi, dengan memindai QR yang ditampilkan petugas atau dibantu petugas. Batas waktunya tertulis di tiket. Tiket yang tidak check-in sampai batas itu tidak berlaku lagi.</p>
      </LegalSection>
      <LegalSection title="Saat dipanggil">
        <ul className={listClass}>
          <li>Pelanggan yang sudah check-in dipanggil sesuai urutan pendaftaran.</li>
          <li>Nomor dapat dilewati bila tidak ada jawaban setelah tiga panggilan.</li>
          <li>Nomor yang dilewati dapat dipulihkan satu kali dalam 15 menit. Setelah itu tiket dianggap tidak hadir.</li>
        </ul>
      </LegalSection>
      <LegalSection title="Membatalkan">
        <p>Anda dapat membatalkan tiket dari halaman tiket selama nomor Anda belum dipanggil. Pembatalan tidak dapat diurungkan.</p>
      </LegalSection>
      <LegalSection title="Tautan tiket">
        <p>Siapa pun yang memegang tautan tiket dapat membukanya dan membatalkannya. Simpan untuk diri sendiri. Jika hilang, petugas dapat menerbitkan tautan baru setelah memeriksa identitas Anda.</p>
      </LegalSection>
    </LegalDocument>
  );
}
