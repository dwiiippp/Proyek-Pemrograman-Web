package service

import (
	"context"
	"database/sql"
	"log"
	"time"
)

// AutoValidateService menjalankan validasi absensi otomatis.
// Setiap absensi dengan status 'menunggu' yang sudah lebih dari 1 jam setelah jam_keluar shift
// akan divalidasi otomatis dengan status 'disetujui'.
type AutoValidateService struct {
	db *sql.DB
}

func NewAutoValidateService(db *sql.DB) *AutoValidateService {
	return &AutoValidateService{db: db}
}

// Run menjalankan auto-validation setiap interval.
func (s *AutoValidateService) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Println("[AutoValidate] Service started, running every", interval)

	// Jalankan sekali saat startup
	s.validatePending(ctx)

	for {
		select {
		case <-ctx.Done():
			log.Println("[AutoValidate] Service stopped")
			return
		case <-ticker.C:
			s.validatePending(ctx)
		}
	}
}

// validatePending mencari dan validasi absensi yang sudah lebih dari 1 jam setelah shift berakhir.
func (s *AutoValidateService) validatePending(ctx context.Context) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("[AutoValidate] Error starting transaction: %v", err)
		return
	}
	defer tx.Rollback()

	// Query: cari absensi menunggu yang sudah > 1 jam setelah shift.jam_keluar
	// Menggunakan CAST untuk kompatibilitas PostgreSQL vs MySQL
	rows, err := tx.QueryContext(ctx, `
		SELECT a.id
		FROM absensi a
		JOIN jadwal_kerja j ON j.id = a.jadwal_kerja_id
		JOIN shift s ON s.id = j.shift_id
		WHERE a.status_validasi = 'menunggu'
		  AND CAST(a.jam_keluar_aktual AS DATE) = a.tanggal_absensi
		  AND NOW() > (a.jam_keluar_aktual + INTERVAL '1 hour')
		ORDER BY a.id
		FOR UPDATE
	`)
	if err != nil {
		log.Printf("[AutoValidate] Error querying pending absences: %v", err)
		return
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			log.Printf("[AutoValidate] Error scanning row: %v", err)
			rows.Close()
			return
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		log.Printf("[AutoValidate] Error iterating rows: %v", err)
		return
	}
	rows.Close()

	if len(ids) == 0 {
		return
	}

	// Update semua absensi ke status 'disetujui'
	for _, id := range ids {
		_, err := tx.ExecContext(ctx, `
			UPDATE absensi
			SET status_validasi = 'disetujui',
			    divalidasi_oleh = NULL,
			    divalidasi_pada = NOW(),
			    updated_at = NOW()
			WHERE id = ? AND status_validasi = 'menunggu'
		`, id)
		if err != nil {
			log.Printf("[AutoValidate] Error updating absensi %d: %v", id, err)
			return
		}
	}

	if err := tx.Commit(); err != nil {
		log.Printf("[AutoValidate] Error committing transaction: %v", err)
		return
	}

	log.Printf("[AutoValidate] Auto-validated %d absences", len(ids))
}
