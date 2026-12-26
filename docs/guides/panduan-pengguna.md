# Panduan Pengguna Antrein

Panduan ini untuk petugas loket, supervisor, dan administrator. Bagian terakhir dapat dibagikan kepada pelanggan.

Perkiraan waktu di Antrein bukan janji temu. Pendaftar daring dan pendaftar di tempat memakai satu urutan nomor yang sama.

## Petugas loket

### Memulai

1. Buka `/staff/login`, lalu masuk dengan nama pengguna dan kata sandi dari administrator.
2. Saat pertama kali masuk, pilih **Ganti sandi** di kiri bawah.
3. Buka **Loket saya**, pilih loket, lalu tekan **Buka loket**. Satu loket hanya dapat dibuka oleh satu petugas, dan satu petugas hanya dapat membuka satu loket.

### Memanggil dan melayani

| Keadaan | Tombol | Yang terjadi |
|---|---|---|
| Loket kosong | **Panggil berikutnya** | Pelanggan terdepan yang sudah check-in dipanggil. Nomornya tampil di layar umum dan di tiketnya |
| Pelanggan belum datang ke loket | **Panggil ulang** | Paling banyak tiga panggilan, dengan jeda sekurangnya satu menit |
| Pelanggan datang | **Mulai layani** | Layar umum berhenti menampilkan panggilan |
| Selesai | **Selesaikan layanan** | Catatan internal boleh diisi. Pelanggan tidak dapat melihatnya |
| Tiga panggilan tidak dijawab | **Lewati** | Pilih alasan. Loket bebas memanggil nomor lain |
| Pelanggan yang dilewati kembali dalam 15 menit | **Panggil kembali** | Hanya satu kali untuk setiap tiket |

Jika tombol **Lewati** belum muncul padahal pelanggan tidak datang, panggil ulang dulu sampai tiga kali. Jika lima menit sudah lewat sebelum tiga panggilan, minta bantuan supervisor.

### Pelanggan tanpa ponsel

1. Buka **Daftar di tempat** dan isi data pelanggan.
2. Bacakan persetujuan penggunaan data. Centang hanya jika pelanggan setuju.
3. Tekan **Terbitkan nomor**, lalu sampaikan nomornya. Pelanggan yang membawa ponsel dapat memindai kode tiketnya.

### Membantu check-in

Buka **Daftar antrean**, cari nomor atau nama lengkap, buka tiketnya, pilih **Catat kedatangan**, lalu pilih alasannya. Lakukan hanya jika pelanggan sudah berada di lokasi.

Tampilkan **QR check-in** di pintu masuk. Kodenya berganti sendiri, jadi jangan dicetak.

### Menutup

Selesaikan tiket yang sedang dilayani, lalu tutup loket. Loket dengan tiket berjalan tidak dapat ditutup.

## Supervisor

**Pantauan** menampilkan semua antrean dan loket di lokasi Anda. Tindakan berikut ada di rincian tiket. Setiap tindakan meminta alasan dan tercatat atas nama Anda.

| Tindakan | Kapan dipakai |
|---|---|
| **Lewati** sebelum tiga panggilan | Petugas tidak dapat menunggu lebih lama |
| **Pindahkan loket** | Loket pemanggil tidak dapat melayani. Loket tujuan harus kosong dan melayani layanan yang sama |
| **Perpanjang batas check-in** | Pelanggan memberi tahu akan terlambat. Satu kali, paling lama 30 menit |
| **Tandai tidak hadir** | Pelanggan yang sudah dipulihkan tetap tidak datang |
| **Batalkan tiket** | Permintaan pelanggan yang sudah dipastikan, tiket ganda, atau pelanggaran aturan |
| **Buat tautan tiket baru** | Tautan tiket hilang atau diketahui orang lain. Periksa identitas pelanggan lebih dulu |

Di **Jadwal**, supervisor dapat menutup hari atau pendaftaran untuk tanggal tertentu. Melonggarkan jadwal adalah wewenang administrator.

Setelah jam tutup, periksa **Pantauan**. Pelanggan yang sudah check-in tetapi tidak sempat dipanggil perlu dibatalkan dengan alasan.

## Administrator

Urutan menyiapkan lokasi baru:

1. **Lokasi**: nama, kode, zona waktu, dan petunjuk kedatangan. Kode tidak dapat diubah lagi.
2. **Layanan**: awalan nomor, kuota harian, lama layanan, dan batas pendaftaran.
3. **Jadwal**: jam buka setiap hari, lalu tanggal khusus seperti hari libur.
4. **Loket**: nomor loket dan layanan yang dilayani.
5. **Pengguna**: akun, peran, dan lokasi setiap petugas.

Hal yang perlu diketahui:

- Lokasi, layanan, dan loket dinonaktifkan, bukan dihapus. Riwayatnya tetap ada.
- Zona waktu dan awalan nomor terkunci selama masih ada tiket aktif.
- Kuota boleh diturunkan di bawah jumlah tiket yang sudah terbit. Tiket yang ada tetap berlaku dan pendaftaran baru berhenti.
- Menambah pengecualian tidak membatalkan tiket yang sudah terbit. Aplikasi menampilkan jumlahnya supaya pelanggan dapat dihubungi.
- Mengubah peran, lokasi, status, atau kata sandi pengguna langsung mengakhiri sesinya.
- **Laporan** dapat diunduh sebagai CSV tanpa data pribadi. Setiap unduhan tercatat. **Median selisih dari perkiraan** menunjukkan seberapa jauh waktu panggilan meleset dari perkiraan saat pelanggan check-in. Jika angkanya besar, periksa lama pelayanan di pengaturan layanan.
- **Catatan audit** tidak dapat diubah atau dihapus oleh siapa pun lewat aplikasi.

## Layar umum

Buka `/display/KODE-LOKASI` di layar ruang tunggu, lalu aktifkan layar penuh. Suara awalnya mati. Untuk menyalakannya, tekan **Suara mati** dan centang pilihan pembacaan nomor. Pengaturan ini berlaku untuk perangkat itu saja.

Jika muncul keterangan bahwa koneksi terputus, nomor di layar mungkin sudah lama. Umumkan nomor secara lisan sampai keterangan itu hilang.

## Untuk pelanggan

1. Pilih lokasi, layanan, dan tanggal, lalu isi nama dan nomor telepon.
2. Simpan tautan tiket. Tautan itu adalah tiket Anda, jadi jangan dibagikan.
3. Datang sebelum batas check-in yang tertulis di tiket. Lewat dari batas itu, nomor tidak berlaku.
4. Pindai kode QR di lokasi atau minta bantuan petugas.
5. Tunggu sampai nomor Anda tampil di layar atau di tiket, lalu datang ke loket yang disebut.

Tiket dapat dibatalkan sendiri selama belum dipanggil.
