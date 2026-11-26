# Penjadwalan Individual dan Massal

## Fitur
- Admin dapat membuat jadwal secara individual untuk satu pekerja.
- Admin dapat membuat jadwal massal untuk beberapa pekerja sekaligus.
- Daftar pekerja dapat difilter berdasarkan kategori `harian` atau `bulanan`.
- Pada mode massal, admin dapat memilih seluruh pekerja yang sedang terlihat setelah filter diterapkan.
- Shift dan tanggal berlaku untuk seluruh pekerja yang dipilih.

## Aturan penyimpanan
- Semua ID pekerja divalidasi sebagai pekerja aktif.
- Shift divalidasi sebagai shift aktif.
- ID pekerja ganda dalam satu permintaan ditolak.
- Penyimpanan massal menggunakan satu transaksi database.
- Jika salah satu pekerja sudah memiliki jadwal pada tanggal yang sama, seluruh batch dibatalkan. Tidak ada jadwal yang tersimpan sebagian.
- Constraint unik `pekerja_id + tanggal_jadwal` yang sudah ada tetap menjadi perlindungan terakhir terhadap jadwal ganda.

## File yang diubah
- `internal/repository/jadwal.go`
- `internal/service/jadwal.go`
- `internal/handler/jadwal.go`
- `templates/jadwal/form.html`
- `static/css/modules/admin.css`

## Cara mencoba
1. Login sebagai admin.
2. Buka menu Jadwal Kerja lalu pilih Tambah Jadwal.
3. Pilih metode `Massal`.
4. Pilih kategori `Harian` atau `Bulanan` pada filter.
5. Gunakan `Pilih semua yang terlihat` atau centang beberapa nama.
6. Pilih shift dan tanggal.
7. Simpan jadwal. Kalender akan menampilkan konfirmasi jumlah pekerja yang berhasil dijadwalkan.

Mode `Individual` tetap tersedia untuk penjadwalan satu pekerja. Pada halaman edit, pemilihan tetap individual.
