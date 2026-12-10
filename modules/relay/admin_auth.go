package relay

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	adminTokenMu sync.Mutex
	adminTokens  = make(map[string]time.Time)
)

// adminCookieDomain mengembalikan Domain cookie admin dari env ADMIN_COOKIE_DOMAIN.
// Tanpa ini cookie bersifat host-only (ai.praktik.web.id) sehingga tidak pernah
// terkirim ke dashboard di pulse.praktik.web.id -> login selalu gagal.
func adminCookieDomain() string {
	return strings.TrimSpace(os.Getenv("ADMIN_COOKIE_DOMAIN"))
}

func (s *RelayServer) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if r.Method != "POST" {
		s.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	expectedUser := os.Getenv("ADMIN_USERNAME")
	if expectedUser == "" {
		expectedUser = "admin"
	}
	expectedPass := os.Getenv("ADMIN_PASSWORD")
	if expectedPass == "" {
		expectedPass = "admin123"
	}

	if req.Username != expectedUser || req.Password != expectedPass {
		s.writeError(w, http.StatusUnauthorized, "invalid_credentials", "Username atau password salah")
		return
	}

	token, err := generateRandomBase64URL(32)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "token_error", "Gagal membuat sesi")
		return
	}

	adminTokenMu.Lock()
	adminTokens[token] = time.Now().Add(24 * time.Hour)
	adminTokenMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "relay_admin_token",
		Value:    token,
		Path:     "/",
		Domain:   adminCookieDomain(),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
		MaxAge:   86400,
	})

	s.writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"username":      expectedUser,
	})
}

func (s *RelayServer) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if c, err := r.Cookie("relay_admin_token"); err == nil && c.Value != "" {
		adminTokenMu.Lock()
		delete(adminTokens, c.Value)
		adminTokenMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "relay_admin_token",
		Value:    "",
		Path:     "/",
		Domain:   adminCookieDomain(),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
		MaxAge:   -1,
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"authenticated": false})
}

func (s *RelayServer) handleAdminMe(w http.ResponseWriter, r *http.Request) {
	var auth string
	if c, err := r.Cookie("relay_admin_token"); err == nil && c.Value != "" {
		auth = strings.TrimSpace(c.Value)
	} else {
		auth = strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	}

	adminTokenMu.Lock()
	exp, ok := adminTokens[auth]
	if ok && time.Now().After(exp) {
		delete(adminTokens, auth)
		ok = false
	}
	adminTokenMu.Unlock()

	if !ok || auth == "" {
		s.writeError(w, http.StatusUnauthorized, "unauthorized", "Sesi tidak valid atau sudah berakhir")
		return
	}

	s.writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
	})
}
