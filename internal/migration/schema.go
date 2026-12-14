package migration

import (
	"database/sql"
	"log"
)

func InitSchema(db *sql.DB) error {
	log.Println("[Migration] InitSchema called")
	
	schema := `
-- Drop tables if exists
DROP TABLE IF EXISTS koreksi_gaji, potongan_kasbon_gaji, gaji, periode_gaji, kasbon,
  validasi_presensi_harian, absensi, jadwal_kerja, shift, riwayat_gaji, pekerja, sessions, users CASCADE;

-- Drop types if exists
DROP TYPE IF EXISTS role_user CASCADE;
DROP TYPE IF EXISTS status_status CASCADE;
DROP TYPE IF EXISTS kategori_kerja CASCADE;
DROP TYPE IF EXISTS status_validasi CASCADE;
DROP TYPE IF EXISTS jenis_periode CASCADE;
DROP TYPE IF EXISTS jenis_koreksi CASCADE;
DROP TYPE IF EXISTS status_periode CASCADE;
DROP TYPE IF EXISTS status_kasbon CASCADE;

-- Create ENUM types
CREATE TYPE role_user AS ENUM ('admin', 'pekerja');
CREATE TYPE status_status AS ENUM ('aktif', 'nonaktif');
CREATE TYPE kategori_kerja AS ENUM ('harian', 'bulanan');
CREATE TYPE status_validasi AS ENUM ('menunggu', 'disetujui', 'ditolak');
CREATE TYPE jenis_periode AS ENUM ('mingguan', 'bulanan');
CREATE TYPE jenis_koreksi AS ENUM ('tambah', 'kurang');
CREATE TYPE status_periode AS ENUM ('terbuka', 'ditutup');
CREATE TYPE status_kasbon AS ENUM ('aktif', 'lunas');

CREATE TABLE users (
  id            SERIAL PRIMARY KEY,
  nama          VARCHAR(100) NOT NULL,
  email         VARCHAR(255) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  role          role_user NOT NULL,
  status        status_status NOT NULL DEFAULT 'aktif',
  created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at    TIMESTAMP NULL DEFAULT NULL,
  deleted_at    TIMESTAMP NULL DEFAULT NULL
);

CREATE TABLE sessions (
  token      VARCHAR(64) NOT NULL PRIMARY KEY,
  user_id    INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at TIMESTAMP NOT NULL
);
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);

CREATE TABLE pekerja (
  id             SERIAL PRIMARY KEY,
  user_id        INT NOT NULL UNIQUE REFERENCES users(id),
  nik            VARCHAR(20) NOT NULL UNIQUE,
  kategori_kerja kategori_kerja NOT NULL,
  tanggal_masuk  DATE NOT NULL,
  tanggal_keluar DATE NULL,
  status         status_status NOT NULL DEFAULT 'aktif',
  created_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at     TIMESTAMP NULL DEFAULT NULL,
  deleted_at     TIMESTAMP NULL DEFAULT NULL
);

CREATE TABLE riwayat_gaji (
  id              SERIAL PRIMARY KEY,
  pekerja_id      INT NOT NULL REFERENCES pekerja(id),
  nominal_gaji    DECIMAL(12,2) NOT NULL,
  tanggal_berlaku DATE NOT NULL,
  created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (pekerja_id, tanggal_berlaku)
);
CREATE INDEX idx_riwayat_gaji_pekerja ON riwayat_gaji(pekerja_id);

CREATE TABLE shift (
  id         SERIAL PRIMARY KEY,
  nama_shift VARCHAR(50) NOT NULL,
  jam_masuk  TIME NOT NULL,
  jam_keluar TIME NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT NULL,
  deleted_at TIMESTAMP NULL DEFAULT NULL
);

CREATE TABLE jadwal_kerja (
  id             SERIAL PRIMARY KEY,
  pekerja_id     INT NOT NULL REFERENCES pekerja(id),
  shift_id       INT NOT NULL REFERENCES shift(id),
  tanggal_jadwal DATE NOT NULL,
  created_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (pekerja_id, tanggal_jadwal)
);
CREATE INDEX fk_jadwal_shift ON jadwal_kerja(shift_id);

CREATE TABLE absensi (
  id                SERIAL PRIMARY KEY,
  pekerja_id        INT NOT NULL REFERENCES pekerja(id),
  jadwal_kerja_id   INT NOT NULL UNIQUE REFERENCES jadwal_kerja(id),
  tanggal_absensi   DATE NOT NULL,
  jam_masuk_aktual  TIMESTAMP NOT NULL,
  jam_keluar_aktual TIMESTAMP NOT NULL,
  menit_terlambat   INT NULL,
  jam_lembur        DECIMAL(4,2) NULL,
  status_validasi   status_validasi NOT NULL DEFAULT 'menunggu',
  catatan_validasi  TEXT NULL,
  divalidasi_oleh   INT NULL REFERENCES users(id),
  divalidasi_pada   TIMESTAMP NULL,
  created_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        TIMESTAMP NULL DEFAULT NULL
);
CREATE INDEX idx_absensi_tanggal ON absensi(tanggal_absensi);
CREATE INDEX fk_absensi_pekerja ON absensi(pekerja_id);
CREATE INDEX fk_absensi_validator ON absensi(divalidasi_oleh);

CREATE TABLE validasi_presensi_harian (
  id               SERIAL PRIMARY KEY,
  tanggal_presensi DATE NOT NULL UNIQUE,
  divalidasi_oleh  INT NOT NULL REFERENCES users(id),
  divalidasi_pada  TIMESTAMP NOT NULL,
  created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX fk_validasi_presensi_user ON validasi_presensi_harian(divalidasi_oleh);

CREATE TABLE kasbon (
  id                SERIAL PRIMARY KEY,
  pekerja_id        INT NOT NULL REFERENCES pekerja(id),
  tanggal_pengajuan DATE NOT NULL,
  nominal_kasbon    DECIMAL(12,2) NOT NULL,
  sisa_kasbon       DECIMAL(12,2) NOT NULL,
  keterangan        TEXT NULL,
  status            status_kasbon NOT NULL DEFAULT 'aktif',
  created_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX fk_kasbon_pekerja ON kasbon(pekerja_id);

CREATE TABLE periode_gaji (
  id                 SERIAL PRIMARY KEY,
  jenis_periode      jenis_periode NOT NULL,
  tanggal_mulai      DATE NOT NULL,
  tanggal_selesai    DATE NOT NULL,
  tanggal_pembayaran DATE NULL,
  status             status_periode NOT NULL DEFAULT 'terbuka',
  created_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (jenis_periode, tanggal_mulai, tanggal_selesai)
);

CREATE TABLE gaji (
  id                       SERIAL PRIMARY KEY,
  periode_gaji_id          INT NOT NULL REFERENCES periode_gaji(id),
  pekerja_id               INT NOT NULL REFERENCES pekerja(id),
  gaji_pokok               DECIMAL(12,2) NOT NULL DEFAULT 0.00,
  jumlah_hari_hadir        INT NOT NULL DEFAULT 0,
  potongan_terlambat       DECIMAL(12,2) NOT NULL DEFAULT 0.00,
  upah_lembur              DECIMAL(12,2) NOT NULL DEFAULT 0.00,
  penyesuaian_proporsional DECIMAL(12,2) NOT NULL DEFAULT 0.00,
  gaji_kotor               DECIMAL(12,2) NOT NULL DEFAULT 0.00,
  potongan_kasbon          DECIMAL(12,2) NOT NULL DEFAULT 0.00,
  gaji_bersih              DECIMAL(12,2) NOT NULL DEFAULT 0.00,
  created_at               TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (periode_gaji_id, pekerja_id)
);
CREATE INDEX fk_gaji_pekerja ON gaji(pekerja_id);

CREATE TABLE potongan_kasbon_gaji (
  id               SERIAL PRIMARY KEY,
  gaji_id          INT NOT NULL REFERENCES gaji(id),
  kasbon_id        INT NOT NULL REFERENCES kasbon(id),
  nominal_potongan DECIMAL(12,2) NOT NULL,
  created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX fk_potongan_gaji ON potongan_kasbon_gaji(gaji_id);
CREATE INDEX fk_potongan_kasbon ON potongan_kasbon_gaji(kasbon_id);

CREATE TABLE koreksi_gaji (
  id                     SERIAL PRIMARY KEY,
  periode_gaji_tujuan_id INT NOT NULL REFERENCES periode_gaji(id),
  gaji_sumber_id         INT NOT NULL REFERENCES gaji(id),
  pekerja_id             INT NOT NULL REFERENCES pekerja(id),
  jenis_koreksi          jenis_koreksi NOT NULL,
  nominal                DECIMAL(12,2) NOT NULL,
  alasan                 TEXT NULL,
  created_at             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX fk_koreksi_gaji_sumber ON koreksi_gaji(gaji_sumber_id);
CREATE INDEX fk_koreksi_pekerja ON koreksi_gaji(pekerja_id);
CREATE INDEX fk_koreksi_periode ON koreksi_gaji(periode_gaji_tujuan_id);
`

	// Check if tables exist
	var exists bool
	err := db.QueryRow(`SELECT EXISTS (
		SELECT 1 FROM information_schema.tables 
		WHERE table_schema = 'public' AND table_name = 'users'
	)`).Scan(&exists)
	
	if err != nil {
		return err
	}

	if exists {
		log.Println("[Migration] Tables already exist, skipping schema creation")
		return nil
	}

	log.Println("[Migration] Creating database schema...")
	_, err = db.Exec(schema)
	if err != nil {
		log.Printf("[Migration] Error: %v", err)
		return err
	}

	log.Println("[Migration] Schema created successfully")
	return nil
}
