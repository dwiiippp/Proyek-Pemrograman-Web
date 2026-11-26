# Dokumen Pengujian User Flow

## Sistem Penggajian Pekerja Harian dan Shift --- Konveksi Mitra Jaya

**Versi:** 1.0\
**Jenis dokumen:** Rencana dan checklist pengujian user flow\
**Acuan utama:** *Topik Project Akhir Web Programming*, Topik 3 ---
Sistem Penggajian Pekerja Harian dan Shift.

------------------------------------------------------------------------

## 1. Tujuan Pengujian

Dokumen ini digunakan untuk menguji alur penggunaan aplikasi dari sisi
Admin dan Pekerja dengan skenario operasional Konveksi Mitra Jaya.
Pengujian memastikan bahwa fitur utama mendukung kebutuhan pada Topik 3,
yaitu:

1.  Pengelolaan data pekerja dan riwayat upah.
2.  Pengelolaan jadwal shift.
3.  Pencatatan absensi berupa jam masuk dan jam keluar.
4.  Perhitungan gaji per periode, termasuk lembur, potongan
    keterlambatan, potongan kasbon, dan gaji proporsional.
5.  Penutupan periode gaji dan koreksi.
6.  Penyediaan slip gaji setiap pekerja dan rekap biaya gaji serta
    lembur per periode.

Pengujian dilakukan melalui antarmuka aplikasi sebagaimana pengguna
mengoperasikannya. Pengujian bukan hanya memastikan tombol dapat diklik,
tetapi juga memastikan hasil proses dan aturan bisnisnya benar.

## 2. Ruang Lingkup dan Batasan

### 2.1 Ruang lingkup

-   Login Admin dan Pekerja.
-   Pengelolaan 40 data pekerja simulasi.
-   Pengelolaan kategori pekerja harian dan bulanan.
-   Pengelolaan riwayat perubahan upah.
-   Penjadwalan shift pagi dan shift siang, secara individual maupun
    massal apabila fitur tersebut tersedia.
-   Pencatatan dan validasi absensi.
-   Pengelolaan kasbon dan pemotongannya.
-   Pemrosesan gaji mingguan pekerja harian dan bulanan pekerja bulanan.
-   Penguncian periode setelah gaji diproses dan dibayarkan.
-   Koreksi pada periode berikutnya.
-   Akses slip gaji dan rekap gaji/lembur.

### 2.2 Di luar ruang lingkup

Pengujian tidak menilai hal yang tidak disebutkan dalam Topik 3,
misalnya integrasi mesin fingerprint, transfer gaji otomatis ke bank,
atau integrasi pajak, kecuali fitur tersebut memang ditambahkan dalam
requirement aplikasi.

### 2.3 Aktor

  -----------------------------------------------------------------------
  Aktor                               Tanggung jawab yang diuji
  ----------------------------------- -----------------------------------
  Admin                               Mengelola data pekerja, upah,
                                      jadwal, validasi absensi, kasbon,
                                      penggajian, penutupan periode,
                                      koreksi, dan laporan.

  Pekerja                             Mengakses akun sendiri, melihat
                                      jadwal, mencatat jam masuk/keluar,
                                      serta melihat informasi gaji/slip
                                      yang menjadi haknya.
  -----------------------------------------------------------------------

Catatan: pembagian tindakan di atas merupakan skenario pengujian
berdasarkan peran aplikasi. Aturan bisnis penggajian tetap mengacu pada
Topik 3.

## 3. Skenario Operasional Perusahaan

### 3.1 Profil simulasi

Konveksi Mitra Jaya disimulasikan memiliki 40 pekerja, sesuai skala
kasus pada topik project.

  Kategori            Jumlah data simulasi
  ----------------- ----------------------
  Pekerja harian                        30
  Pekerja bulanan                       10
  Total                             **40**

Pembagian shift untuk data simulasi:

  Shift   Jam kerja        Alokasi simulasi
  ------- -------------- ------------------
  Pagi    07.00--15.00           20 pekerja
  Siang   15.00--23.00           20 pekerja

Pembagian 30 pekerja harian, 10 pekerja bulanan, dan alokasi 20 pekerja
per shift adalah komposisi dataset pengujian. Topik project menyebut
sekitar 40 pekerja dan dua rentang shift, tetapi tidak menetapkan
komposisi kategori maupun jumlah pekerja per shift.

### 3.2 Periode penggajian

  -----------------------------------------------------------------------
  Jenis pekerja           Dasar penggajian        Periode dan pembayaran
  ----------------------- ----------------------- -----------------------
  Harian                  Jumlah hari hadir       Mingguan, Senin sampai
                                                  Sabtu; dibayarkan
                                                  setiap Sabtu

  Bulanan                 Gaji tetap bulanan      Bulanan

  Bulanan masuk/berhenti  Gaji proporsional       Mengikuti periode bulan
  di tengah bulan                                 terkait
  -----------------------------------------------------------------------

### 3.3 Data uji khusus

Gunakan pekerja yang sudah tersedia pada database dummy. Untuk
memudahkan pencatatan hasil, beri label peran uji berikut pada data yang
sesuai:

  -----------------------------------------------------------------------
  Label uji                           Kondisi yang harus tersedia
  ----------------------------------- -----------------------------------
  H-01                                Pekerja harian dengan absensi
                                      normal

  H-02                                Pekerja harian terlambat tepat 15
                                      menit

  H-03                                Pekerja harian terlambat lebih dari
                                      15 menit

  H-04                                Pekerja harian memiliki jam lembur

  H-05                                Pekerja harian memiliki kasbon
                                      aktif

  H-06                                Pekerja harian mengalami perubahan
                                      upah dengan tanggal berlaku

  H-07                                Pekerja harian memiliki hari tanpa
                                      absensi

  B-01                                Pekerja bulanan dengan kehadiran
                                      normal

  B-02                                Pekerja bulanan mulai bekerja di
                                      tengah bulan

  B-03                                Pekerja bulanan berhenti di tengah
                                      bulan

  B-04                                Pekerja bulanan memiliki
                                      keterlambatan dan/atau lembur
  -----------------------------------------------------------------------

Satu pekerja dapat memenuhi lebih dari satu label uji. Pastikan data uji
tidak saling bertentangan dan tanggal efektif riwayat upah sesuai dengan
tanggal absensi.

## 4. Aturan Bisnis sebagai Acuan Expected Result

Aturan berikut harus digunakan sebagai dasar pemeriksaan hasil aplikasi.

  -----------------------------------------------------------------------
  ID                      Aturan dari Topik 3     Hasil yang diharapkan
  ----------------------- ----------------------- -----------------------
  BR-01                   Pekerja harian dibayar  Hari tanpa kehadiran
                          berdasarkan jumlah hari tidak dihitung sebagai
                          hadir.                  hari kerja berbayar.

  BR-02                   Periode gaji harian     Perhitungan periode
                          adalah Senin--Sabtu dan harian mencakup rentang
                          dibayar setiap Sabtu.   Senin sampai Sabtu.

  BR-03                   Pekerja bulanan         Gaji bulanan
                          menerima gaji tetap per menggunakan besaran
                          bulan.                  upah bulanan yang
                                                  berlaku.

  BR-04                   Pekerja bulanan yang    Gaji tidak otomatis
                          mulai atau berhenti di  dihitung satu bulan
                          tengah bulan dibayar    penuh; nilai mengikuti
                          proporsional.           rumus proporsional
                                                  aplikasi yang
                                                  disepakati.

  BR-05                   Perubahan upah berlaku  Absensi sebelum tanggal
                          mulai tanggal tertentu. efektif memakai upah
                                                  lama; tanggal efektif
                                                  dan sesudahnya memakai
                                                  upah baru.

  BR-06                   Shift pagi 07.00--15.00 Jadwal dan jam kerja
                          dan shift siang         mengikuti shift yang
                          15.00--23.00.           dipilih.

  BR-07                   Upah per jam pekerja    Sistem menggunakan
                          harian = upah harian ÷  pembagi 8 untuk pekerja
                          8.                      harian.

  BR-08                   Upah per jam pekerja    Sistem menggunakan
                          bulanan = gaji bulanan  pembagi 173 untuk
                          ÷ 173.                  pekerja bulanan.

  BR-09                   Terlambat lebih dari 15 Keterlambatan 15 menit
                          menit dipotong upah     tidak memenuhi syarat
                          satu jam.               potongan; keterlambatan
                                                  16 menit atau lebih
                                                  dikenakan potongan satu
                                                  jam upah.

  BR-10                   Lembur jam pertama =    Tarif jam pertama dan
                          1,5 kali upah per jam;  jam berikutnya dihitung
                          jam berikutnya = 2 kali terpisah.
                          upah per jam.           

  BR-11                   Potongan kasbon per     Potongan tidak boleh
                          periode maksimal 30%    melampaui batas 30%.
                          dari gaji periode       
                          tersebut.               

  BR-12                   Sisa kasbon dipotong    Saldo kasbon yang belum
                          pada periode            terpotong tetap
                          berikutnya.             tercatat dan dibawa ke
                                                  periode selanjutnya.

  BR-13                   Setelah gaji diproses   Perubahan absensi pada
                          dan dibayarkan, periode periode tertutup harus
                          ditutup dan absensi     ditolak/diblokir.
                          tidak boleh diubah.     

  BR-14                   Kesalahan setelah       Koreksi tidak mengubah
                          periode ditutup         data absensi periode
                          dikoreksi pada periode  yang sudah ditutup.
                          berikutnya.             

  BR-15                   Pemilik membutuhkan     Slip per pekerja dan
                          slip gaji setiap        rekap periode dapat
                          pekerja serta rekap     ditampilkan/diakses.
                          biaya gaji dan lembur   
                          per periode.            
  -----------------------------------------------------------------------

**Catatan penting tentang gaji proporsional:** Topik 3 mewajibkan
pembayaran proporsional, tetapi tidak menyebutkan rumus pembagi hari
kalender atau hari kerja. Karena itu, penguji harus mencatat rumus yang
benar-benar ditetapkan pada requirement aplikasi/dosen. Jangan
menyatakan angka nominal sebagai benar sebelum rumus tersebut
disepakati.

## 5. Skenario User Flow Admin

### ADM-01 --- Login Admin

**Tujuan:** Memastikan Admin dapat masuk ke aplikasi dengan akun yang
benar.

**Prasyarat:** Akun Admin tersedia dan aktif.

**Langkah:** 1. Buka halaman login. 2. Masukkan email Admin. 3. Masukkan
password yang benar. 4. Tekan tombol masuk.

**Expected result:** - Login berhasil. - Admin diarahkan ke
halaman/dashboard Admin. - Menu pengelolaan Admin tampil. - Admin tidak
diarahkan ke halaman khusus Pekerja.

### ADM-02 --- Login gagal

**Tujuan:** Memastikan sistem menangani kredensial salah.

**Langkah:** 1. Buka halaman login. 2. Masukkan email terdaftar dengan
password salah. 3. Tekan tombol masuk. 4. Ulangi dengan email yang tidak
terdaftar.

**Expected result:** - Login ditolak pada kedua kondisi. - Pesan
kesalahan tampil dengan posisi dan desain yang rapi di dalam kartu
login. - Sistem tidak menampilkan password. - Pesan tidak membocorkan
apakah email tertentu terdaftar.

### ADM-03 --- Melihat 40 data pekerja

**Tujuan:** Memastikan dataset operasional dapat dikelola Admin.

**Prasyarat:** Seeder akun dan data pekerja sudah dijalankan.

**Langkah:** 1. Login sebagai Admin. 2. Buka menu Data Pekerja. 3.
Periksa jumlah data. 4. Gunakan pencarian atau pagination jika tersedia.
5. Filter kategori harian dan bulanan jika tersedia.

**Expected result:** - Data simulasi menampilkan 40 pekerja. - Komposisi
dataset: 30 harian dan 10 bulanan. - Detail pekerja menampilkan kategori
dan status yang sesuai. - Filter kategori menampilkan data sesuai
kategori yang dipilih.

### ADM-04 --- Mengelola data pekerja dan riwayat upah

**Tujuan:** Memastikan data pekerja dan riwayat perubahan upah tersimpan
benar.

**Langkah:** 1. Buka detail salah satu pekerja. 2. Periksa kategori
kerja dan tanggal masuk. 3. Tambahkan atau perbarui riwayat upah dengan
tanggal berlaku tertentu. 4. Simpan perubahan. 5. Buka kembali detail
pekerja.

**Expected result:** - Data tersimpan dan tampil kembali. - Riwayat upah
tidak menghilangkan catatan upah sebelumnya. - Tanggal berlaku perubahan
upah dapat ditelusuri. - Upah yang berlaku pada tanggal absensi dapat
ditentukan dari riwayat tersebut.

### ADM-05 --- Membuat jadwal shift individual

**Tujuan:** Memastikan Admin dapat menjadwalkan satu pekerja.

**Langkah:** 1. Buka menu Jadwal. 2. Pilih tambah jadwal. 3. Pilih
metode individual. 4. Pilih satu pekerja. 5. Pilih shift pagi atau
siang. 6. Pilih tanggal. 7. Simpan jadwal.

**Expected result:** - Jadwal tersimpan untuk pekerja dan tanggal yang
dipilih. - Shift pagi menggunakan 07.00--15.00. - Shift siang
menggunakan 15.00--23.00. - Jadwal dapat ditemukan pada daftar/kalender
jadwal.

### ADM-06 --- Membuat jadwal shift massal

**Tujuan:** Memastikan Admin dapat membuat jadwal untuk beberapa pekerja
sekaligus.

**Langkah:** 1. Buka menu Jadwal dan pilih tambah jadwal. 2. Pilih
metode massal. 3. Pilih kategori Harian. 4. Pilih semua pekerja harian
atau beberapa pekerja tertentu. 5. Pilih shift dan tanggal. 6. Simpan
jadwal. 7. Ulangi untuk kategori Bulanan.

**Expected result:** - Pemilihan kategori Harian hanya menampilkan
pekerja harian. - Pemilihan kategori Bulanan hanya menampilkan pekerja
bulanan. - Admin dapat memilih semua atau sebagian pekerja. - Jadwal
tersimpan untuk seluruh pekerja yang dipilih. - Jika satu pekerja tidak
dapat dijadwalkan karena benturan/duplikasi, sistem memberi informasi
yang jelas dan tidak meninggalkan data batch dalam kondisi setengah
tersimpan apabila proses dirancang atomik.

Catat jumlah jadwal yang berhasil dibuat dan cocokkan dengan jumlah
pekerja yang dipilih.

### ADM-07 --- Memeriksa dan memvalidasi absensi

**Tujuan:** Memastikan catatan jam masuk dan keluar dapat diperiksa
sebelum penggajian.

**Langkah:** 1. Buka menu Absensi/Presensi. 2. Pilih tanggal dan/atau
periode. 3. Periksa catatan jam masuk dan jam keluar pekerja. 4. Periksa
pekerja yang belum memiliki catatan absensi. 5. Periksa pekerja yang
terlambat atau memiliki jam lembur. 6. Lakukan validasi sesuai mekanisme
aplikasi.

**Expected result:** - Data absensi dapat ditelusuri berdasarkan pekerja
dan tanggal. - Jam masuk dan jam keluar terlihat. - Catatan yang belum
lengkap atau belum divalidasi dapat dikenali. - Data yang telah
divalidasi memiliki status yang jelas. - Data absensi yang menjadi dasar
gaji dapat diperiksa Admin.

### ADM-08 --- Mencatat dan memproses kasbon

**Tujuan:** Memastikan kasbon tercatat dan potongannya mengikuti batas
periode.

**Langkah:** 1. Buka menu Kasbon. 2. Pilih pekerja. 3. Masukkan nominal
dan keterangan kasbon. 4. Simpan. 5. Buka kembali riwayat kasbon
pekerja. 6. Proses penggajian pada periode terkait. 7. Periksa potongan
kasbon dan sisa saldo.

**Expected result:** - Kasbon terhubung dengan pekerja yang benar. -
Nominal dan sisa kasbon tercatat. - Potongan dalam satu periode tidak
melebihi 30% dari gaji periode tersebut. - Sisa kasbon dibawa ke periode
berikutnya.

### ADM-09 --- Memproses gaji mingguan pekerja harian

**Tujuan:** Memastikan gaji harian dihitung berdasarkan absensi
Senin--Sabtu.

**Prasyarat:** Absensi periode sudah tersedia dan telah
diperiksa/divalidasi sesuai alur aplikasi.

**Langkah:** 1. Buka menu Penggajian. 2. Buat atau pilih periode
mingguan Senin--Sabtu. 3. Pilih tanggal pembayaran hari Sabtu. 4.
Jalankan pratinjau/perhitungan gaji. 5. Periksa daftar pekerja harian.
6. Periksa hari hadir, upah harian, lembur, keterlambatan, dan kasbon.
7. Simpan/proses sesuai alur aplikasi.

**Expected result:** - Periode mencakup Senin sampai Sabtu. - Pekerja
harian dibayar berdasarkan jumlah hari hadir. - Hari tanpa kehadiran
tidak dihitung sebagai hari hadir. - Komponen lembur, potongan
keterlambatan, dan kasbon dihitung sesuai aturan. - Total gaji periode
dapat ditinjau sebelum penutupan.

### ADM-10 --- Menguji batas keterlambatan 15 menit

**Tujuan:** Memastikan batas keterlambatan diterapkan tepat.

**Langkah:** 1. Gunakan data pekerja dengan keterlambatan tepat 15
menit. 2. Hitung/pratinjau gaji. 3. Gunakan data pekerja lain dengan
keterlambatan 16 menit. 4. Hitung/pratinjau gaji kembali.

**Expected result:** - Keterlambatan tepat 15 menit tidak dikenakan
potongan satu jam berdasarkan aturan "lebih dari 15 menit". -
Keterlambatan 16 menit dikenakan potongan satu jam upah. - Upah satu jam
pekerja harian dihitung dari upah harian ÷ 8. - Upah satu jam pekerja
bulanan dihitung dari gaji bulanan ÷ 173.

### ADM-11 --- Menguji perhitungan lembur

**Tujuan:** Memastikan tarif lembur jam pertama dan jam berikutnya
dibedakan.

**Langkah:** 1. Gunakan pekerja dengan satu jam lembur. 2. Pratinjau
gaji. 3. Gunakan pekerja dengan dua jam lembur. 4. Pratinjau gaji
kembali. 5. Periksa rincian tarif dan total lembur.

**Expected result:** - Jam pertama dihitung 1,5 × upah per jam. - Jam
kedua dan jam berikutnya dihitung 2 × upah per jam. - Upah per jam
menggunakan pembagi sesuai kategori pekerja. - Total lembur masuk ke
rincian dan rekap biaya lembur.

### ADM-12 --- Memproses gaji bulanan dan proporsional

**Tujuan:** Memastikan gaji bulanan dan kasus masuk/berhenti di tengah
bulan dihitung proporsional.

**Langkah:** 1. Pilih periode satu bulan. 2. Periksa pekerja bulanan
yang bekerja selama satu bulan penuh. 3. Periksa pekerja yang mulai
bekerja di tengah bulan. 4. Periksa pekerja yang berhenti di tengah
bulan. 5. Jalankan perhitungan/pratinjau. 6. Periksa dasar tanggal dan
rumus proporsional yang digunakan aplikasi.

**Expected result:** - Pekerja bulanan menerima gaji bulanan sesuai
riwayat upah yang berlaku. - Pekerja yang mulai atau berhenti di tengah
bulan tidak otomatis menerima gaji satu bulan penuh. - Perhitungan
proporsional dapat dijelaskan dan konsisten dengan rumus yang disepakati
pada requirement aplikasi. - Perubahan upah berdasarkan tanggal berlaku
diterapkan pada rentang tanggal yang benar.

### ADM-13 --- Menutup periode gaji

**Tujuan:** Memastikan periode yang telah diproses dan dibayarkan tidak
dapat diubah.

**Langkah:** 1. Pilih periode yang sudah selesai dihitung. 2. Periksa
total gaji dan rincian pekerja. 3. Tandai proses pembayaran sesuai
mekanisme aplikasi. 4. Tutup periode. 5. Coba ubah absensi pada periode
tersebut. 6. Coba ubah data gaji periode tertutup.

**Expected result:** - Status periode berubah menjadi tertutup. -
Absensi pada periode tertutup tidak dapat diubah. - Sistem memberi pesan
yang jelas jika pengguna mencoba melakukan perubahan. - Nilai gaji
periode tertutup tetap konsisten.

### ADM-14 --- Melakukan koreksi pada periode berikutnya

**Tujuan:** Memastikan kesalahan setelah penutupan tidak mengubah
periode lama.

**Langkah:** 1. Gunakan periode yang sudah ditutup. 2. Identifikasi satu
kesalahan perhitungan yang ditemukan setelah penutupan. 3. Buka periode
berikutnya. 4. Catat koreksi sesuai mekanisme aplikasi. 5. Periksa
rincian penggajian periode berikutnya.

**Expected result:** - Data absensi dan hasil periode lama tetap
terkunci. - Koreksi tercatat pada periode berikutnya. - Nilai koreksi
dapat ditelusuri. - Total periode berikutnya memperhitungkan koreksi
sesuai jenis koreksi.

### ADM-15 --- Melihat slip gaji dan rekap periode

**Tujuan:** Memastikan hasil penggajian dapat digunakan pekerja dan
pemilik.

**Langkah:** 1. Buka periode yang sudah diproses. 2. Buka slip gaji
salah satu pekerja. 3. Periksa identitas pekerja dan rincian gaji. 4.
Buka rekap penggajian periode. 5. Periksa total biaya gaji dan total
biaya lembur.

**Expected result:** - Slip gaji tersedia untuk setiap pekerja yang
diproses. - Rincian gaji menunjukkan komponen yang relevan, seperti gaji
pokok, lembur, potongan keterlambatan, potongan kasbon, koreksi, dan
gaji bersih sesuai data. - Rekap menunjukkan biaya gaji dan lembur per
periode. - Angka rekap konsisten dengan total slip pekerja dalam periode
yang sama.

## 6. Skenario User Flow Pekerja

### WRK-01 --- Login Pekerja

**Tujuan:** Memastikan pekerja dapat masuk ke akun masing-masing.

**Langkah:** 1. Buka halaman login. 2. Masukkan email dan password
pekerja. 3. Tekan tombol masuk.

**Expected result:** - Pekerja berhasil masuk. - Pekerja diarahkan ke
halaman/dashboard Pekerja. - Pekerja hanya mengakses informasi miliknya
sesuai hak akses. - Menu khusus Admin tidak dapat diakses oleh akun
Pekerja.

### WRK-02 --- Melihat jadwal shift pribadi

**Tujuan:** Memastikan pekerja mengetahui jadwalnya.

**Langkah:** 1. Login sebagai Pekerja. 2. Buka menu Jadwal Saya. 3.
Periksa tanggal, nama shift, jam mulai, dan jam selesai.

**Expected result:** - Jadwal yang tampil sesuai pekerja yang login. -
Shift pagi tampil 07.00--15.00. - Shift siang tampil 15.00--23.00. -
Pekerja tidak melihat jadwal pribadi pekerja lain sebagai jadwal
miliknya.

### WRK-03 --- Mencatat jam masuk

**Tujuan:** Memastikan pekerja dapat mencatat waktu mulai kerja.

**Langkah:** 1. Buka menu Absensi. 2. Pilih/akses tindakan jam masuk
sesuai antarmuka. 3. Catat jam masuk. 4. Periksa hasil pencatatan.

**Expected result:** - Jam masuk tercatat pada tanggal dan pekerja yang
benar. - Data terkait jadwal/shift sesuai dengan mekanisme aplikasi. -
Sistem memberi konfirmasi atau status pencatatan.

### WRK-04 --- Mencatat jam keluar

**Tujuan:** Memastikan pekerja dapat melengkapi catatan kehadiran.

**Langkah:** 1. Buka menu Absensi. 2. Akses tindakan jam keluar. 3.
Catat jam keluar. 4. Periksa riwayat absensi hari tersebut.

**Expected result:** - Jam keluar tercatat. - Catatan jam masuk dan jam
keluar dapat dilihat sebagai satu rangkaian absensi. - Durasi melewati
jam shift dapat menjadi dasar perhitungan lembur sesuai aturan aplikasi.

### WRK-05 --- Melihat riwayat absensi

**Tujuan:** Memastikan pekerja dapat memeriksa catatan kehadirannya.

**Langkah:** 1. Buka menu riwayat absensi. 2. Pilih rentang tanggal jika
tersedia. 3. Periksa jam masuk, jam keluar, dan status validasi.

**Expected result:** - Riwayat yang tampil hanya milik pekerja yang
login. - Data tanggal dan waktu sesuai dengan catatan yang dibuat. -
Status validasi terlihat jika disediakan aplikasi.

### WRK-06 --- Melihat hasil penggajian dan slip gaji

**Tujuan:** Memastikan pekerja dapat melihat hasil pembayaran miliknya.

**Langkah:** 1. Buka menu Gaji/Slip Gaji. 2. Pilih periode yang
tersedia. 3. Buka slip gaji.

**Expected result:** - Pekerja hanya dapat melihat slip gajinya
sendiri. - Periode dan rincian pembayaran sesuai hasil penggajian
Admin. - Nilai gaji bersih sama dengan nilai pada rekap Admin untuk
pekerja dan periode yang sama.

### WRK-07 --- Memastikan pembatasan akses

**Tujuan:** Memastikan pekerja tidak dapat membuka fungsi Admin.

**Langkah:** 1. Login sebagai Pekerja. 2. Coba membuka URL halaman
pengelolaan pekerja. 3. Coba membuka URL pengelolaan upah atau
pemrosesan gaji Admin.

**Expected result:** - Akses ditolak atau diarahkan sesuai mekanisme
otorisasi. - Data dan fungsi Admin tidak dapat digunakan oleh akun
Pekerja.

## 7. Skenario Uji Negatif dan Batas Kasus

  -----------------------------------------------------------------------
  ID                      Kondisi uji             Expected result
  ----------------------- ----------------------- -----------------------
  NEG-01                  Email benar, password   Login ditolak dan pesan
                          salah                   kesalahan tampil.

  NEG-02                  Email tidak terdaftar   Login ditolak dengan
                                                  pesan yang tidak
                                                  membocorkan status
                                                  email.

  NEG-03                  Pekerja tidak memiliki  Sistem tidak mengaitkan
                          jadwal pada tanggal     absensi dengan jadwal
                          yang dipilih            pekerja lain.

  NEG-04                  Jam masuk atau jam      Data ditandai belum
                          keluar belum lengkap    lengkap/tidak siap
                                                  dihitung sesuai
                                                  validasi aplikasi.

  NEG-05                  Keterlambatan tepat 15  Tidak dikenakan
                          menit                   potongan satu jam.

  NEG-06                  Keterlambatan lebih     Dikenakan potongan satu
                          dari 15 menit           jam upah.

  NEG-07                  Potongan kasbon akan    Sistem membatasi
                          melebihi 30% gaji       potongan maksimal 30%;
                          periode                 sisanya dibawa ke
                                                  periode berikutnya.

  NEG-08                  Absensi periode         Perubahan ditolak.
                          tertutup dicoba diubah  

  NEG-09                  Pekerja mencoba         Akses ditolak.
                          mengakses halaman Admin 

  NEG-10                  Pekerja mencoba melihat Akses ditolak.
                          slip pekerja lain       

  NEG-11                  Jadwal massal memuat    Pekerja yang tidak
                          pekerja yang tidak      sesuai kategori tidak
                          sesuai kategori filter  boleh ikut tersimpan.

  NEG-12                  Jadwal ganda untuk      Sistem menolak atau
                          pekerja dan tanggal     menangani duplikasi
                          yang sama               sesuai aturan aplikasi;
                                                  tidak boleh membuat
                                                  data ganda tanpa
                                                  kendali.
  -----------------------------------------------------------------------

## 8. Checklist Pelaksanaan Pengujian

Isi kolom status setelah setiap skenario benar-benar diuji pada
aplikasi.

  ID       Skenario                        Status          Bukti/Catatan
  -------- ------------------------------- --------------- ---------------
  ADM-01   Login Admin                     ☐ Belum diuji   
  ADM-02   Login gagal                     ☐ Belum diuji   
  ADM-03   Melihat 40 data pekerja         ☐ Belum diuji   
  ADM-04   Data pekerja dan riwayat upah   ☐ Belum diuji   
  ADM-05   Jadwal individual               ☐ Belum diuji   
  ADM-06   Jadwal massal                   ☐ Belum diuji   
  ADM-07   Validasi absensi                ☐ Belum diuji   
  ADM-08   Kasbon                          ☐ Belum diuji   
  ADM-09   Gaji mingguan                   ☐ Belum diuji   
  ADM-10   Batas keterlambatan             ☐ Belum diuji   
  ADM-11   Perhitungan lembur              ☐ Belum diuji   
  ADM-12   Gaji bulanan proporsional       ☐ Belum diuji   
  ADM-13   Penutupan periode               ☐ Belum diuji   
  ADM-14   Koreksi periode berikutnya      ☐ Belum diuji   
  ADM-15   Slip gaji dan rekap             ☐ Belum diuji   
  WRK-01   Login Pekerja                   ☐ Belum diuji   
  WRK-02   Jadwal pribadi                  ☐ Belum diuji   
  WRK-03   Jam masuk                       ☐ Belum diuji   
  WRK-04   Jam keluar                      ☐ Belum diuji   
  WRK-05   Riwayat absensi                 ☐ Belum diuji   
  WRK-06   Slip gaji pribadi               ☐ Belum diuji   
  WRK-07   Pembatasan akses                ☐ Belum diuji   

Status yang dapat digunakan: - **Lulus:** hasil aktual sesuai expected
result. - **Gagal:** hasil aktual tidak sesuai expected result. -
**Belum diuji:** skenario belum dijalankan. - **Tidak berlaku:** fitur
memang tidak termasuk implementasi aplikasi; berikan alasan.

## 9. Kriteria Penerimaan Demo

Pengujian user flow dinyatakan siap untuk demo apabila:

1.  Admin dan Pekerja dapat login dengan hak akses yang benar.
2.  Admin dapat mengelola data 40 pekerja simulasi.
3.  Kategori harian dan bulanan dapat dibedakan.
4.  Jadwal shift dapat dibuat dan dilihat kembali.
5.  Pekerja dapat mencatat jam masuk dan jam keluar.
6.  Data absensi dapat diperiksa sebelum digunakan dalam penggajian.
7.  Perhitungan gaji harian dan bulanan mengikuti aturan Topik 3.
8.  Batas keterlambatan, tarif lembur, dan batas potongan kasbon
    diterapkan dengan benar.
9.  Gaji proporsional dapat diuji untuk pekerja bulanan yang mulai atau
    berhenti di tengah bulan.
10. Periode yang sudah diproses dan dibayarkan dapat ditutup dan
    absensinya tidak dapat diubah.
11. Kesalahan setelah penutupan dicatat sebagai koreksi periode
    berikutnya.
12. Slip gaji pekerja dan rekap biaya gaji/lembur tersedia dan
    konsisten.

Skenario yang gagal harus dicatat beserta langkah reproduksi, hasil
aktual, hasil yang diharapkan, dan bukti tangkapan layar. Jangan
menandai skenario lulus sebelum benar-benar dijalankan.

## 10. Format Pencatatan Bug

Gunakan format berikut untuk setiap temuan.

  Kolom                Isi
  -------------------- ----------------------------------------------
  ID Bug               BUG-001, BUG-002, dan seterusnya
  Skenario             ID pengujian terkait
  Langkah reproduksi   Urutan tindakan sampai bug muncul
  Expected result      Hasil yang seharusnya
  Actual result        Hasil yang benar-benar muncul
  Bukti                Nama screenshot/video
  Prioritas            Tinggi / Sedang / Rendah
  Status perbaikan     Terbuka / Diperbaiki / Diuji ulang / Selesai

## 11. Catatan Acuan dan Asumsi

-   Aturan numerik seperti periode gaji, jam shift, pembagi upah per
    jam, ambang keterlambatan, tarif lembur, dan batas potongan kasbon
    pada dokumen ini diambil dari Topik 3.
-   Jumlah tepat 40 pekerja dan komposisi 30 pekerja harian serta 10
    pekerja bulanan adalah dataset simulasi yang digunakan untuk
    pengujian, bukan pembagian yang diwajibkan oleh dokumen topik.
-   Topik 3 tidak menetapkan rumus rinci pembagi untuk gaji proporsional
    pekerja bulanan. Rumus tersebut harus mengikuti requirement aplikasi
    atau keputusan yang disepakati sebelum pengujian nominal.
-   Topik 3 menyatakan kasbon dipotong dari gaji, tetapi tidak merinci
    apakah pekerja mengajukan kasbon melalui akun sendiri atau Admin
    mencatatnya. Uji alur sesuai fitur yang benar-benar tersedia pada
    aplikasi.
-   Topik 3 menyatakan pekerja mencatat jam masuk dan jam keluar. Detail
    mekanisme pencatatan (misalnya tombol check-in/check-out atau input
    oleh petugas) mengikuti implementasi aplikasi.
-   Dokumen ini adalah rencana pengujian. Status lulus/gagal harus diisi
    berdasarkan hasil pengujian aktual, bukan diasumsikan.

------------------------------------------------------------------------

**Acuan:** *Topik Project Akhir Web Programming*, Topik 3 --- Sistem
Penggajian Pekerja Harian dan Shift, Konveksi Mitra Jaya.
