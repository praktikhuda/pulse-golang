package relay

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
)

var (
	defaultServer *RelayServer
	initOnce      sync.Once
)

// InitRelay initializes the relay ConfigManager, TokenWarmer, UpstreamClient, and RelayServer once.
func InitRelay() *RelayServer {
	initOnce.Do(func() {
		credPath := os.Getenv("RELAY_CREDENTIALS_PATH")
		if credPath == "" {
			if _, err := os.Stat("credentials.json"); err == nil {
				credPath = "credentials.json"
			} else {
				credPath = filepath.Join("..", "..", "relay", "credentials.json")
			}
		}

		cm, err := NewConfigManager(credPath)
		if err != nil {
			log.Printf("[RELAY] Warning: failed to load credentials from %s: %v", credPath, err)
		}

		// GUARD: bila kredensial gagal dimuat, cm == nil. Jangan pasang token warmer
		// (akan panic di GetAllAccounts) dan jangan jalankan warmer background.
		if cm == nil {
			log.Printf("[RELAY] FATAL-ish: ConfigManager nil, relay berjalan tanpa akun. Periksa credentials.json.")
			tw := NewTokenWarmer(nil, &http.Client{Timeout: 30 * time.Second})
			upstream := NewUpstreamClient()
			defaultServer = NewRelayServer(nil, tw, upstream)
			return
		}

		tw := NewTokenWarmer(cm, &http.Client{Timeout: 30 * time.Second})
		go tw.StartBackgroundWarmer(context.Background(), 10*time.Minute)

		upstream := NewUpstreamClient()
		defaultServer = NewRelayServer(cm, tw, upstream)
		log.Printf("[RELAY] Initialized (credentials: %s)", credPath)
	})
	return defaultServer
}

// RelayRoutes mounts all relay HTTP endpoints onto the Fiber router.
func RelayRoutes(r fiber.Router) {
	srv := InitRelay()
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	handler := adaptor.HTTPHandler(mux)

	// Root & health: teruskan ke handler relay agar identik dengan gateway produksi
	// (root = info gateway JSON, /health = status runtime). Tanpa ini Fiber memakai
	// handler "/" milik main.go dan /health menjadi 404.
	r.Get("/", handler)
	r.Get("/health", handler)

	r.Get("/v1/models", handler)
	r.Post("/v1/chat/completions", handler)
	r.Post("/chat/completions", handler)

	r.Get("/:scope/v1/models", handler)
	r.Post("/:scope/v1/chat/completions", handler)
	r.Post("/:scope/chat/completions", handler)

	r.All("/api/stats/*", handler)
	r.All("/api/quota", handler)
	r.All("/api/accounts/toggle", handler)
	r.All("/api/accounts/delete", handler)
	r.All("/api/accounts/add", handler)
	r.All("/api/admin/login", handler)
	// logout wajib di-mount: sebelumnya hanya terdaftar di mux internal sehingga
	// POST /api/admin/logout membalas 404 dan sesi tidak pernah terhapus.
	r.All("/api/admin/logout", handler)
	r.Get("/api/admin/me", handler)

	r.Get("/auth/codex/start", handler)
	r.Post("/auth/codex/callback", handler)
	r.Get("/callback", handler)

	r.Get("/auth/kiro/start", handler)
	r.Post("/auth/kiro/poll", handler)
}
