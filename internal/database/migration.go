package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// RunMigrations mengeksekusi seluruh berkas SQL migrasi yang belum pernah diterapkan
func RunMigrations(ctx context.Context, migrationDir string) error {
	if PgxPool == nil {
		return fmt.Errorf("database pool belum diinisialisasi")
	}

	if migrationDir == "" {
		migrationDir = "./internal/database/migration"
	}

	// 1. Pastikan tabel schema_migrations tersedia
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(255) PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`
	if _, err := PgxPool.Exec(ctx, createTableQuery); err != nil {
		return fmt.Errorf("gagal membuat tabel schema_migrations: %w", err)
	}

	// 2. Baca seluruh berkas .sql di direktori migrasi
	entries, err := os.ReadDir(migrationDir)
	if err != nil {
		return fmt.Errorf("gagal membaca direktori migrasi '%s': %w", migrationDir, err)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, entry.Name())
		}
	}

	// Urutkan nama berkas (0_setup.sql, 1_users.sql, 2_allowed_apps.sql, dst.)
	sort.Strings(files)

	appliedCount := 0
	for _, file := range files {
		// Cek apakah berkas sudah pernah dieksekusi
		var exists int
		checkQuery := `SELECT 1 FROM schema_migrations WHERE version = $1 LIMIT 1`
		errCheck := PgxPool.QueryRow(ctx, checkQuery, file).Scan(&exists)
		if errCheck == nil && exists == 1 {
			continue // Sudah dieksekusi sebelumnya
		}

		// Baca konten berkas SQL
		filePath := filepath.Join(migrationDir, file)
		content, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("gagal membaca berkas migrasi '%s': %w", file, err)
		}

		// Eksekusi dalam database transaction (ACID)
		tx, err := PgxPool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("gagal memulai transaksi migrasi '%s': %w", file, err)
		}

		if _, err := tx.Exec(ctx, string(content)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("gagal mengeksekusi SQL di berkas '%s': %w", file, err)
		}

		// Catat ke schema_migrations
		insertQuery := `INSERT INTO schema_migrations (version) VALUES ($1)`
		if _, err := tx.Exec(ctx, insertQuery, file); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("gagal mencatat riwayat migrasi '%s': %w", file, err)
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("gagal commit transaksi migrasi '%s': %w", file, err)
		}

		log.Printf("[MIGRASI] Berhasil diterapkan: %s", file)
		appliedCount++
	}

	if appliedCount > 0 {
		log.Printf("[MIGRASI] Total %d migrasi baru berhasil diterapkan.", appliedCount)
	} else {
		log.Println("[MIGRASI] Skema database sudah mutakhir (tidak ada migrasi baru).")
	}

	return nil
}
