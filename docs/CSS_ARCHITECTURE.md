# Arsitektur CSS

Aplikasi menggunakan satu fondasi visual untuk Admin dan Pekerja. Perbedaan peran hanya berada pada shell navigasi dan komponen fitur yang memang khusus peran.

## Urutan pemuatan

`templates/layout.html` memuat stylesheet dengan urutan berikut:

1. `static/css/global.css` — reset, design tokens, font Inter, warna, radius, dan skala tipografi.
2. `static/css/components.css` — komponen bersama dan helper integrasi.
3. `static/css/admin.css` atau `static/css/portal.css` — kerangka navigasi sesuai peran.
4. `static/css/modules/admin.css` atau `static/css/modules/worker.css` — gaya fitur sesuai peran.
5. `static/css/design-system.css` — menyamakan tipografi, header, sidebar, card, form, tabel, tombol, dan badge Admin/Pekerja.
6. `static/css/responsive.css` — breakpoint dan perilaku responsif global.
7. `static/css/login.css` hanya dimuat untuk halaman sebelum login.

## Aturan pemeliharaan

- Ubah warna, font, skala teks, radius, dan shadow bersama di `global.css`.
- Ubah komponen bersama di `components.css` atau `design-system.css`.
- Ubah kerangka Admin di `admin.css`; ubah kerangka Pekerja di `portal.css`.
- Ubah fitur Admin di `modules/admin.css`.
- Ubah fitur Pekerja di `modules/worker.css`.
- Aturan responsive lintas halaman ditempatkan di `responsive.css`.
- Jangan menambahkan kembali stylesheet per halaman melalui `pageStyles`. Pemilihan stylesheet peran sudah dilakukan di `layout.html`.
- `style.css` adalah stylesheet lama yang dipertahankan sebagai arsip/frozen dan tidak dimuat oleh layout.

## Standar tipografi

- Judul halaman: `--type-page-title`
- Judul bagian: `--type-section-title`
- Judul card: `--type-card-title`
- Isi: `--type-body`
- Label: `--type-label`
- Isi tabel: `--type-table`
- Teks pendukung: `--type-small`

Admin dan Pekerja menggunakan keluarga font Inter serta skala tipografi yang sama.


## Konsistensi komponen

- Header halaman admin dan pekerja menggunakan pola tata letak bersama.
- Judul halaman mengikuti `--type-page-title`; teks pendukung menggunakan 13 px.
- Card menggunakan `.card__header` untuk judul dan `.card__body` untuk konten.
- Tabel operasional memakai header 11 px dan isi 13 px.
- Form presensi memiliki tata letak fitur di `modules/worker.css`; skala label dan kontrol tetap mengikuti aturan bersama di `design-system.css`.
- Perubahan layout lintas role ditempatkan di `design-system.css`; jangan membuat ulang aturan yang sama di file modul.
