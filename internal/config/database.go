package config

import (
	"database/sql"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)


func InitDB() (*sql.DB, error) {

	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: File .env tidak ditemukan, membaca dari environment OS")
	}

	// 2. Ambil string koneksi
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("FATAL: DB_URL tidak ditemukan di environment")
	}

	// 3. Buka koneksi
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Gagal membuka koneksi database: %v", err)
	}

	// 4. Test Ping
	if err := db.Ping(); err != nil {
		log.Fatalf("Database tidak merespons: %v", err)
	}

	log.Println("Berhasil terhubung ke PostgreSQL!")
	return db, nil
}
