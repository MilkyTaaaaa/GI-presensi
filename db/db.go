package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

var Pool *pgxpool.Pool

// Fungsi initDB untuk menginisialisasi koneksi ke PostgreSQL
func InitDB() {
	
	url := "postgres://postgres:root@localhost:5432/presensikelas"

	// Konfigurasi koneksi pool
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		log.Fatalf("Gagal untuk parse config: %v", err)
	}

	// Mengatur maksimum koneksi idle dan waktu timeout
	config.MaxConns = 10
	config.MaxConnLifetime = 15 * time.Minute

	// Membuat pool koneksi ke PostgreSQL
	Pool, err = pgxpool.ConnectConfig(context.Background(), config)
	if err != nil {
		log.Fatalf("Gagal membuat connection pool: %v", err)
	}

	// Cek apakah koneksi berhasil
	err = Pool.Ping(context.Background())
	if err != nil {
		log.Fatalf("Gagal tersambung ke database: %v", err)
		os.Exit(1)
	}

	fmt.Println("Database berhasil terkoneksi")
}

// Fungsi untuk menutup koneksi pool
func CloseDB() {
	Pool.Close()
}
