package main

import (
	"database/sql"
	"log"
	"os"

	"penggajian/internal/config"
	"penggajian/internal/migration"
)

func main() {
	cfg := config.Load()
	db, err := config.OpenDB(cfg)
	if err != nil {
		log.Fatalf("db connection failed: %v", err)
	}
	defer db.Close()

	if err := migration.InitSchema(db); err != nil {
		log.Fatalf("migration failed: %v", err)
	}
	log.Println("Migration successful")
}
