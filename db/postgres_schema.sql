-- Drop types if exists (for re-run)
DROP TYPE IF EXISTS role_user CASCADE;
DROP TYPE IF EXISTS status_status CASCADE;
DROP TYPE IF EXISTS kategori_kerja CASCADE;
DROP TYPE IF EXISTS status_validasi CASCADE;
DROP TYPE IF EXISTS jenis_periode CASCADE;
DROP TYPE IF EXISTS jenis_koreksi CASCADE;

-- Create ENUM types
CREATE TYPE role_user AS ENUM ('admin', 'pekerja');
CREATE TYPE status_status AS ENUM ('aktif', 'nonaktif');
CREATE TYPE kategori_kerja AS ENUM ('harian', 'bulanan');
CREATE TYPE status_validasi AS ENUM ('menunggu', 'disetujui', 'ditolak');
CREATE TYPE jenis_periode AS ENUM ('mingguan', 'bulanan');
CREATE TYPE jenis_koreksi AS ENUM ('tambah', 'kurang');
CREATE TYPE status_periode AS ENUM ('terbuka', 'ditutup');