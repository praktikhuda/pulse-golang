package main

import (
	// "context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	// "auth/internal/database"
	// "auth/internal/s3"
	"auth/router"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: Tidak dapat memuat file .env. Menggunakan variabel lingkungan sistem.")
	}
}

func main() {
	// 1. Koneksi ke Database PostgreSQL
	// database.InitPostgres()
	// defer database.ClosePostgres()

	// 2. Jalankan Auto-Migration SQL jika AUTO_MIGRATE=true
	// autoMigrate := os.Getenv("AUTO_MIGRATE")
	// if autoMigrate == "" || autoMigrate == "true" {
	// 	log.Println("Memeriksa migrasi database otomatis...")
	// 	if err := database.RunMigrations(context.Background(), "./internal/database/migration"); err != nil {
	// 		log.Printf("Peringatan migrasi database: %v", err)
	// 	}
	// }

	// 3. Inisialisasi MinIO S3
	// s3.InitMinio()

	// 4. Konfigurasi batas upload BodyLimit (Default: 100MB)
	maxUploadMB, _ := strconv.Atoi(os.Getenv("MAX_UPLOAD_SIZE_MB"))
	if maxUploadMB <= 0 {
		maxUploadMB = 100
	}

	// 5. Inisialisasi Fiber App
	app := fiber.New(fiber.Config{
		BodyLimit: maxUploadMB * 1024 * 1024,
		AppName:   "Go Modular Template",
	})

	// 6. Global Middlewares
	// a. Recover Middleware (Anti-Crash Guard saat runtime panic)
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	// b. Logger Middleware (Pencatatan Latency, Method, Path, Status)
	app.Use(logger.New(logger.Config{
		Format:     "[${time}] ${status} - ${latency} | ${method} ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
	}))

	// c. CORS Middleware
	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			return true
		},
		AllowCredentials: true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-API-KEY",
			"X-Upload-ID",
			"X-Part-Number",
		},
	}))

	// 7. Register Routes
	router.RegisterRoutes(app)

	// 8. Health Check Endpoint
	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "success",
			"message": "Template Go Service up and running",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// 9. Server Port & Graceful Shutdown
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Starting server on port %s (Max BodyLimit: %dMB)...", port, maxUploadMB)
		if err := app.Listen(":" + port); err != nil {
			log.Printf("Server stop listening: %v", err)
		}
	}()

	// Menunggu sinyal interrupt (Ctrl+C atau SIGTERM)
	<-quit
	log.Println("Menerima sinyal shutdown, menutup server dengan aman (Graceful Shutdown)...")

	if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
		log.Fatalf("Gagal shutdown server secara graceful: %v", err)
	}

	log.Println("Server berhasil ditutup dengan sempurna.")
}
