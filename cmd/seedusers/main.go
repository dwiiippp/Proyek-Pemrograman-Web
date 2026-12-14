package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"penggajian/internal/config"
	"penggajian/internal/service"
)

type SeedUser struct {
	Nama     string
	Email    string
	Role     string
	Password string
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.Load()

	// Seeder hanya boleh dijalankan di development.
	if !cfg.IsDev() {
		return fmt.Errorf("seeder hanya boleh dijalankan pada APP_ENV=development")
	}
	if os.Getenv("SEED_USERS_ENABLED") != "true" {
		return fmt.Errorf("seeder dinonaktifkan: atur SEED_USERS_ENABLED=true di .env")
	}

	defaultWorkerPassword := os.Getenv("SEED_DEFAULT_WORKER_PASSWORD")

	users := []SeedUser{
		{"Admin Mitra Jaya", "admin@mitrajaya.test", "admin", os.Getenv("SEED_ADMIN_PASSWORD")},
		{"Budi", "budi@mitrajaya.test", "pekerja", os.Getenv("SEED_BUDI_PASSWORD")},
		{"Siti", "siti@mitrajaya.test", "pekerja", os.Getenv("SEED_SITI_PASSWORD")},
		{"Andi", "andi@mitrajaya.test", "pekerja", os.Getenv("SEED_ANDI_PASSWORD")},
		{"Dewi", "dewi@mitrajaya.test", "pekerja", os.Getenv("SEED_DEWI_PASSWORD")},
	}

	// 36 akun tambahan agar roster berjumlah 40 pekerja.
	namaPekerjaTambahan := []string{
		"Agus Pratama",
		"Rina Oktaviani",
		"Dimas Saputra",
		"Putri Maharani",
		"Rudi Hartono",
		"Lestari Wulandari",
		"Fajar Nugroho",
		"Wulan Sari",
		"Arif Setiawan",
		"Nia Kurnia",
		"Eko Prasetyo",
		"Maya Anggraini",
		"Joko Susilo",
		"Fitri Handayani",
		"Bayu Pamungkas",
		"Intan Permata",
		"Hendra Wijaya",
		"Sari Puspita",
		"Dedi Kurniawan",
		"Ayu Lestari",
		"Rizky Firmansyah",
		"Nadia Putri",
		"Yoga Pratama",
		"Lina Marlina",
		"Tono Supriyadi",
		"Desi Rahmawati",
		"Farhan Akbar",
		"Citra Pertiwi",
		"Wahyu Hidayat",
		"Rani Amelia",
		"Doni Saputra",
		"Eka Safitri",
		"Galih Ramadhan",
		"Tiara Putri",
		"Agus Setiawan",
		"Melati Salsabila",
	}
	if strings.TrimSpace(defaultWorkerPassword) == "" {
		return fmt.Errorf("SEED_DEFAULT_WORKER_PASSWORD belum diisi untuk 36 akun pekerja tambahan")
	}
	for i, nama := range namaPekerjaTambahan {
		nomor := i + 5
		users = append(users, SeedUser{
			Nama:     nama,
			Email:    fmt.Sprintf("pekerja%02d@mitrajaya.test", nomor),
			Role:     "pekerja",
			Password: defaultWorkerPassword,
		})
	}

	// Validasi seluruh password sebelum ada perubahan database.
	for _, user := range users {
		if strings.TrimSpace(user.Password) == "" {
			return fmt.Errorf("password untuk akun %s belum diisi", user.Email)
		}
		if len(user.Password) < 8 {
			return fmt.Errorf("password akun %s minimal 8 karakter", user.Email)
		}
	}

	// Ubah plaintext menjadi bcrypt hash.
	for i := range users {
		hash, err := service.HashPassword(users[i].Password)
		if err != nil {
			return fmt.Errorf("gagal melakukan hashing untuk %s: %w", users[i].Email, err)
		}
		users[i].Password = hash
	}

	db, err := config.OpenDB(cfg)
	if err != nil {
		return fmt.Errorf("gagal koneksi database: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback()

	query := `
        INSERT INTO users (nama, email, password_hash, role, status)
        VALUES (?, ?, ?, ?, 'aktif')
        ON DUPLICATE KEY UPDATE
            nama = VALUES(nama),
            password_hash = VALUES(password_hash),
            role = VALUES(role),
            status = 'aktif',
            deleted_at = NULL
    `
	for _, user := range users {
		_, err := tx.ExecContext(ctx, query, user.Nama, user.Email, user.Password, user.Role)
		if err != nil {
			return fmt.Errorf("gagal menyimpan akun %s: %w", user.Email, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gagal menyimpan transaksi: %w", err)
	}

	fmt.Println("Seeder akun berhasil dijalankan.")
	fmt.Println("Total akun diproses:", len(users), "(1 admin + 40 pekerja)")
	fmt.Println("Password 36 pekerja tambahan menggunakan SEED_DEFAULT_WORKER_PASSWORD.")
	return nil
}
