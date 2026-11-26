# Integrasi Frontend dan Backend

Dokumen ini menjelaskan hasil penggabungan frontend dari paket `Pemweb.zip` ke aplikasi Go.

## Prinsip integrasi

- Backend Go, handler, service, repository, middleware, model, dan SQL dipertahankan.
- HTML frontend dipindahkan ke `templates/` dan menggunakan `html/template`.
- CSS frontend disajikan melalui route statis `/static/`.
- Nilai contoh yang sebelumnya tertulis pada halaman HTML diganti dengan data dari handler.
- Form dan navigasi menggunakan route serta nama field yang sudah tersedia pada backend.

## Halaman yang diintegrasikan

| Halaman frontend | Template Go | Route aplikasi |
|---|---|---|
| Login | `templates/login.html` | `/login` |
| Dashboard admin dan pekerja | `templates/home.html` | `/` |
| Data pekerja | `templates/pekerja/list.html` | `/admin/pekerja` |
| Absensi dan validasi admin | `templates/validasi/list.html`, `templates/validasi/detail.html` | `/admin/validasi` |
| Kasbon admin | `templates/kasbon/list.html` | `/admin/kasbon` |
| Kasbon pekerja | `templates/kasbon/saya.html`, `templates/kasbon/form.html` | `/pekerja/kasbon` |
| Presensi pekerja | `templates/absensi/form.html`, `templates/absensi/riwayat.html` | `/pekerja/absensi` |
| Proses penggajian | `templates/penggajian/index.html` | `/admin/penggajian` |
| Laporan penggajian | `templates/laporan/rekap_gaji.html` | `/admin/laporan/rekap-gaji` |
| Slip gaji pekerja | `templates/slip/saya.html`, `templates/slip/detail.html` | `/pekerja/slip` |

Halaman backend lain seperti shift, jadwal, periode, koreksi gaji, upah, dan laporan lainnya tetap menggunakan template backend yang telah tersedia.

## Penyesuaian form terhadap kontrak backend

- Login menggunakan `email` dan `password`. Role ditentukan oleh akun yang berhasil diautentikasi; frontend tidak mengirim pilihan role.
- Presensi menggunakan `jadwal_id`, `jam_masuk`, dan `jam_keluar`, sesuai input handler absensi.
- Pengajuan kasbon menggunakan `nominal` dan `keterangan`.
- Validasi presensi admin menggunakan `status_<id>` dan `catatan_<id>` untuk setiap presensi pada tanggal terpilih.
- Proses penutupan periode mengikuti alur backend: buka pratinjau, lalu konfirmasi pada route periode terkait.
- Slip gaji ditampilkan dari daftar slip yang telah tersedia; halaman tidak membuat data slip atau melakukan perhitungan di frontend.

Beberapa kontrol statis pada desain awal tidak ditampilkan sebagai aksi karena backend saat ini tidak menyediakan route untuk aksi tersebut (misalnya pengubahan kasbon admin dari halaman daftar). Ini mencegah tampilan mengiklankan aksi yang belum didukung.

## Menjalankan aplikasi

Dari direktori proyek:

```bash
go mod download
go run ./cmd/web
```

Buka `http://localhost:8080`.

Untuk pengujian otomatis:

```bash
go test ./...
```

Pastikan database dan konfigurasi `.env` sudah disiapkan mengikuti petunjuk `README.md`. File `.env` lokal tidak disertakan dalam paket integrasi; gunakan `.env.example` sebagai acuan.

## Catatan verifikasi

Pemeriksaan template dilakukan terhadap seluruh file HTML Go. Pengujian paket Go penuh perlu dijalankan pada lingkungan yang memiliki dependensi `go.mod` dan koneksi database yang sesuai.
