package cache

import (
	"context"
	"log"
	"sync"

	"auth/internal/database"
)

var (
	// 1. Ubah tipe data dari string menjadi map agar bisa menampung banyak domain
	domainCache map[string]bool 
	mu          sync.RWMutex
)

func LoadDomains(ctx context.Context) error {
	rows, err := database.PgxPool.Query(
		ctx,
		"SELECT domain FROM service.domain_cron",
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	// 2. Inisialisasi map sementara
	temp := make(map[string]bool)

	for rows.Next() {
		// 3. Karena kolom 'domain' di DB adalah TEXT/String, scan ke variabel string
		var d string
		err := rows.Scan(&d)
		if err != nil {
			log.Printf("Error scanning row: %v", err)
			continue
		}

		// 4. Masukkan ke map sementara
		temp[d] = true
	}

	// 5. Update cache utama dengan Lock
	mu.Lock()
	domainCache = temp
	mu.Unlock()

	log.Println("Domain cache loaded. Total:", len(domainCache))
	return nil
}

func IsAllowed(domain string) bool {
	mu.RLock()
	defer mu.RUnlock()

	// 6. Cek apakah domain ada di dalam map
	// Jika ada, return true. Jika tidak ada, otomatis return false.
	return domainCache[domain]
}
